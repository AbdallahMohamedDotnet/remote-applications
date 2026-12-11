// Package websocket implements the part of RFC 6455 the Browser needs:
// accepting the drawer's connections in the service and dialing Chromium's
// DevTools sockets. It has no extensions and no subprotocols; Go's standard
// library has no WebSocket, and the Browser keeps to the standard library.
package websocket

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Message opcodes.
const (
	Text   = 1
	Binary = 2
)

const (
	opContinuation = 0
	opClose        = 8
	opPing         = 9
	opPong         = 10

	acceptGUID   = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	writeTimeout = 30 * time.Second
)

// ErrTooLarge is returned when a message exceeds the connection's limit.
var ErrTooLarge = errors.New("websocket: message too large")

// errUnmasked is returned when a client sends an unmasked frame, which RFC
// 6455 requires a server to treat as a protocol error.
var errUnmasked = errors.New("websocket: unmasked client frame")

// Conn is one WebSocket connection. Reads must come from one goroutine;
// writes may come from any.
type Conn struct {
	conn     net.Conn
	reader   *bufio.Reader
	client   bool
	maxBytes int

	writeMu   sync.Mutex
	closeOnce sync.Once
	done      chan struct{}
}

func newConn(conn net.Conn, reader *bufio.Reader, client bool, maxBytes int) *Conn {
	return &Conn{conn: conn, reader: reader, client: client, maxBytes: maxBytes, done: make(chan struct{})}
}

// AcceptKey is the Sec-WebSocket-Accept value for a client's key.
func AcceptKey(key string) string {
	sum := sha1.Sum([]byte(key + acceptGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// Accept completes a client's upgrade request. maxBytes bounds every message
// the client may send; zero means no bound.
func Accept(w http.ResponseWriter, r *http.Request, maxBytes int) (*Conn, error) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, errors.New("websocket: missing Sec-WebSocket-Key")
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("websocket: connection cannot be hijacked")
	}
	conn, buffered, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	fmt.Fprintf(buffered, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", AcceptKey(key))
	if err := buffered.Flush(); err != nil {
		conn.Close()
		return nil, err
	}
	return newConn(conn, buffered.Reader, false, maxBytes), nil
}

// Dial opens a client connection to a ws:// URL. It sends no Origin header,
// so Chromium accepts it without --remote-allow-origins.
func Dial(ctx context.Context, rawURL string, maxBytes int) (*Conn, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	if target.Scheme != "ws" {
		return nil, fmt.Errorf("websocket: unsupported scheme %q", target.Scheme)
	}
	host := target.Host
	if target.Port() == "" {
		host = net.JoinHostPort(target.Hostname(), "80")
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	key := base64.StdEncoding.EncodeToString(nonce)
	request := "GET " + target.RequestURI() + " HTTP/1.1\r\nHost: " + target.Host +
		"\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " + key +
		"\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, request); err != nil {
		conn.Close()
		return nil, err
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		return nil, err
	}
	response.Body.Close()
	if response.StatusCode != http.StatusSwitchingProtocols ||
		!strings.EqualFold(response.Header.Get("Upgrade"), "websocket") ||
		response.Header.Get("Sec-WebSocket-Accept") != AcceptKey(key) {
		conn.Close()
		return nil, fmt.Errorf("websocket: handshake refused (%s)", response.Status)
	}
	_ = conn.SetDeadline(time.Time{})
	return newConn(conn, reader, true, maxBytes), nil
}

// ReadMessage returns the next complete data message, answering pings and
// joining fragments on the way. A close frame is answered and returns io.EOF.
func (c *Conn) ReadMessage() (int, []byte, error) {
	var message []byte
	opcode := 0
	for {
		fin, op, payload, err := c.readFrame(len(message))
		if err != nil {
			if errors.Is(err, ErrTooLarge) || errors.Is(err, errUnmasked) {
				c.Close()
			}
			return 0, nil, err
		}
		switch op {
		case opClose:
			_ = c.writeFrame(opClose, nil)
			c.Close()
			return 0, nil, io.EOF
		case opPing:
			if err := c.writeFrame(opPong, payload); err != nil {
				return 0, nil, err
			}
			continue
		case opPong:
			continue
		}
		if op != opContinuation {
			opcode = op
		}
		message = append(message, payload...)
		if fin {
			return opcode, message, nil
		}
	}
}

func (c *Conn) readFrame(buffered int) (bool, int, []byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(c.reader, header[:]); err != nil {
		return false, 0, nil, err
	}
	fin := header[0]&0x80 != 0
	op := int(header[0] & 0x0f)
	masked := header[1]&0x80 != 0
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var extended [2]byte
		if _, err := io.ReadFull(c.reader, extended[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(extended[:]))
	case 127:
		var extended [8]byte
		if _, err := io.ReadFull(c.reader, extended[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(extended[:])
	}
	if !c.client && !masked {
		return false, 0, nil, errUnmasked
	}
	if c.maxBytes > 0 && uint64(buffered)+length > uint64(c.maxBytes) {
		return false, 0, nil, ErrTooLarge
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c.reader, mask[:]); err != nil {
			return false, 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i&3]
		}
	}
	return fin, op, payload, nil
}

// WriteMessage sends one unfragmented data message.
func (c *Conn) WriteMessage(opcode int, payload []byte) error {
	return c.writeFrame(opcode, payload)
}

// Ping sends an empty ping; the peer's pong keeps the read side alive.
func (c *Conn) Ping() error {
	return c.writeFrame(opPing, nil)
}

func (c *Conn) writeFrame(opcode int, payload []byte) error {
	frame := encodeFrame(opcode, payload, c.client)
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err := c.conn.Write(frame)
	return err
}

// encodeFrame builds a final frame. Clients mask what they send; servers
// must not.
func encodeFrame(opcode int, payload []byte, mask bool) []byte {
	length := len(payload)
	frame := make([]byte, 0, 14+length)
	frame = append(frame, 0x80|byte(opcode))
	maskBit := byte(0)
	if mask {
		maskBit = 0x80
	}
	switch {
	case length < 126:
		frame = append(frame, maskBit|byte(length))
	case length < 65536:
		frame = append(frame, maskBit|126)
		frame = binary.BigEndian.AppendUint16(frame, uint16(length))
	default:
		frame = append(frame, maskBit|127)
		frame = binary.BigEndian.AppendUint64(frame, uint64(length))
	}
	if !mask {
		return append(frame, payload...)
	}
	var key [4]byte
	_, _ = rand.Read(key[:])
	frame = append(frame, key[:]...)
	start := len(frame)
	frame = append(frame, payload...)
	for i := range payload {
		frame[start+i] ^= key[i&3]
	}
	return frame
}

// SetReadDeadline bounds the next read.
func (c *Conn) SetReadDeadline(deadline time.Time) error {
	return c.conn.SetReadDeadline(deadline)
}

// Close closes the connection without a closing handshake.
func (c *Conn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		err = c.conn.Close()
		close(c.done)
	})
	return err
}

// Done is closed once the connection has been closed.
func (c *Conn) Done() <-chan struct{} {
	return c.done
}
