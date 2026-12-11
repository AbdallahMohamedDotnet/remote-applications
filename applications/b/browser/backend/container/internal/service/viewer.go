package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
	"strconv"
	"sync"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/websocket"
)

const (
	// serverIDs is where the service's own DevTools command ids start; replies
	// to them are not forwarded to the drawer.
	serverIDs = 1_000_000_000
	// fastFrameWindow is how many screencast frames may be on the wire to a
	// viewer with a fast link at once; a slow link gets one.
	fastFrameWindow = 3
	fastLinkMs      = 180
	linkReportEvery = 500 * time.Millisecond
	pingEvery       = 25 * time.Second
	viewerTimeout   = 75 * time.Second
	attachTimeout   = 5 * time.Second
	rpcTimeout      = 2 * time.Minute
)

// drawerMethods are the DevTools commands a drawer may send to its attached
// page. Browser-level commands could use the same connection to reach
// targets in a different context.
var drawerMethods = map[string]bool{
	"Emulation.setDeviceMetricsOverride": true, "Emulation.setFocusEmulationEnabled": true,
	"Input.dispatchKeyEvent": true, "Input.dispatchMouseEvent": true, "Input.insertText": true,
	"Inspector.enable": true, "Page.enable": true, "Page.getNavigationHistory": true,
	"Page.handleJavaScriptDialog": true, "Page.startScreencast": true, "Page.stopLoading": true, "Page.stopScreencast": true,
	"Runtime.callFunctionOn": true, "Runtime.evaluate": true, "Runtime.releaseObject": true,
}

// viewer is one drawer's connection. Its fields are guarded by Service.mu.
type viewer struct {
	s    *Service
	id   string
	conn *websocket.Conn

	closed     bool
	session    *session
	page       *page
	tab        string
	generation int
	// viewport is the drawer's latest device metrics; only the newest viewer
	// of a tab applies its own, the others keep theirs for the handoff.
	viewport      json.RawMessage
	viewportOrder int
	frameWidth    float64
	frameHeight   float64
	hasFrameSize  bool
	held          []screencastFrame
	inFlight      int
	sentAt        []time.Time
	ackMs         float64
	lastLink      time.Time
	nextID        int64
	lastTabs      string

	// flushMu keeps a frame's size message and the frame itself together.
	flushMu  sync.Mutex
	stopPing chan struct{}
}

// page is a viewer's DevTools connection to the tab it shows.
type page struct {
	tab       string
	conn      *websocket.Conn
	open      bool
	closed    chan struct{}
	closeOnce sync.Once
}

func (p *page) markClosed() {
	p.closeOnce.Do(func() { close(p.closed) })
}

type screencastFrame struct {
	Data      string          `json:"data"`
	SessionID json.RawMessage `json:"sessionId"`
	Metadata  struct {
		DeviceWidth  float64 `json:"deviceWidth"`
		DeviceHeight float64 `json:"deviceHeight"`
	} `json:"metadata"`
}

type viewerMessage struct {
	Op   string          `json:"op"`
	M    json.RawMessage `json:"m"`
	Tab  json.RawMessage `json:"tab"`
	RID  json.RawMessage `json:"rid"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type cdpReply struct {
	T string `json:"t"`
	M struct {
		ID     int64     `json:"id"`
		Result *struct{} `json:"result,omitempty"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	} `json:"m"`
}

func (s *Service) openViewer(conn *websocket.Conn, id string) {
	v := &viewer{s: s, id: id, conn: conn, nextID: serverIDs, stopPing: make(chan struct{})}
	s.mu.Lock()
	s.viewers[v] = struct{}{}
	s.mu.Unlock()
	go v.ping()
	go v.run()
	v.send(map[string]string{"t": "hello"})
	s.ensureDiscovery()
}

func (v *viewer) run() {
	defer v.close()
	for {
		_ = v.conn.SetReadDeadline(time.Now().Add(viewerTimeout))
		opcode, payload, err := v.conn.ReadMessage()
		if err != nil {
			return
		}
		v.receive(opcode, payload)
	}
}

func (v *viewer) ping() {
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-v.stopPing:
			return
		case <-ticker.C:
			_ = v.conn.Ping()
		}
	}
}

func (v *viewer) send(value any) {
	encoded, err := json.Marshal(value)
	if err == nil {
		v.write(websocket.Text, encoded)
	}
}

func (v *viewer) write(opcode int, payload []byte) {
	v.s.mu.Lock()
	closed := v.closed
	v.s.mu.Unlock()
	if !closed {
		_ = v.conn.WriteMessage(opcode, payload)
	}
}

func (v *viewer) receive(opcode int, payload []byte) {
	s := v.s
	s.touch()
	if opcode == websocket.Binary && len(payload) == 0 {
		v.acknowledged()
		return
	}
	var message viewerMessage
	if json.Unmarshal(payload, &message) != nil {
		return
	}
	switch message.Op {
	case "cdp":
		v.forward(message.M)
	case "attach":
		go v.attach(message.Tab)
	case "detach":
		s.mu.Lock()
		cleanup := v.detachLocked()
		s.mu.Unlock()
		cleanup()
	case "rpc":
		go v.rpc(message)
	}
}

// acknowledged handles the drawer's receipt of a frame. How long that takes
// is the link's round trip plus the time to carry the frame; the drawer
// lowers its stream quality when it grows.
func (v *viewer) acknowledged() {
	s := v.s
	s.mu.Lock()
	if len(v.sentAt) == 0 {
		s.mu.Unlock()
		return
	}
	elapsed := float64(time.Since(v.sentAt[0]).Milliseconds())
	v.sentAt = v.sentAt[1:]
	if v.ackMs > 0 {
		v.ackMs = v.ackMs*0.7 + elapsed*0.3
	} else {
		v.ackMs = elapsed
	}
	var report any
	if now := time.Now(); now.Sub(v.lastLink) >= linkReportEvery {
		v.lastLink = now
		report = map[string]any{"t": "link", "ackMs": math.Round(v.ackMs)}
	}
	v.inFlight--
	s.mu.Unlock()
	if report != nil {
		v.send(report)
	}
	v.flush()
}

func (v *viewer) rpc(message viewerMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()
	result, skip, err := v.rpcResult(ctx, message)
	if skip {
		return
	}
	if err != nil {
		v.send(map[string]any{"t": "rpc", "rid": message.RID, "ok": false, "error": err.Error()})
		return
	}
	v.send(map[string]any{"t": "rpc", "rid": message.RID, "ok": true, "result": result})
}

func (v *viewer) rpcResult(ctx context.Context, message viewerMessage) (any, bool, error) {
	s := v.s
	args := parseAction(message.Args)
	if message.Name == "ports" {
		ports, err := s.listPorts(ctx)
		return ports, false, err
	}
	if message.Name == "action" && args.Action == "start" {
		result, err := s.action(ctx, args, "")
		if err != nil {
			return nil, false, err
		}
		s.mu.Lock()
		if v.closed {
			s.mu.Unlock()
			return nil, true, nil
		}
		cleanup := func() {}
		if v.session == nil || v.session != s.shared {
			if v.session != nil {
				s.releaseSessionLocked(v.session)
			}
			cleanup = v.detachLocked()
			v.session = s.browserSessionLocked()
			v.session.viewers++
			if v.session.timer != nil {
				v.session.timer.Stop()
			}
		}
		sess := v.session
		s.mu.Unlock()
		cleanup()
		select {
		case <-sess.ready:
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
		if sess.err != nil {
			return nil, false, sess.err
		}
		s.mu.Lock()
		v.lastTabs = ""
		s.mu.Unlock()
		s.ensureDiscovery()
		s.schedulePublish()
		return result, false, nil
	}
	s.mu.Lock()
	contextID := ""
	if v.session != nil {
		contextID = v.session.context
	}
	s.mu.Unlock()
	if contextID == "" {
		return nil, false, errStartFirst
	}
	switch message.Name {
	case "tabs":
		tabs, err := s.tabs(ctx, contextID)
		return tabs, false, err
	case "action":
		result, err := s.action(ctx, args, contextID)
		s.schedulePublish()
		return result, false, err
	}
	return nil, false, errUnknownRequest
}

// attach connects the viewer to one tab's DevTools socket.
func (v *viewer) attach(tabRaw json.RawMessage) {
	s := v.s
	s.mu.Lock()
	cleanup := v.detachLocked()
	generation := v.generation
	s.nextViewportOrder++
	order := s.nextViewportOrder
	contextID := ""
	if v.session != nil {
		contextID = v.session.context
	}
	s.mu.Unlock()
	cleanup()

	var tab string
	available := false
	if json.Unmarshal(tabRaw, &tab) == nil && contextID != "" && tabIDPattern.MatchString(tab) {
		ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
		list, err := s.tabs(ctx, contextID)
		cancel()
		available = err == nil && containsTab(list, tab)
	}
	s.mu.Lock()
	if generation != v.generation {
		s.mu.Unlock()
		return
	}
	if !available {
		s.mu.Unlock()
		message := map[string]any{"t": "attached", "error": errGoneTab.Error()}
		if len(tabRaw) > 0 {
			message["tab"] = tabRaw
		}
		v.send(message)
		return
	}
	p := &page{tab: tab, closed: make(chan struct{})}
	v.page, v.tab, v.viewportOrder = p, tab, order
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), attachTimeout)
	conn, err := websocket.Dial(ctx, s.chrome.PageSocketURL(tab), maxChromiumMessageBytes)
	cancel()
	s.mu.Lock()
	if err != nil {
		p.markClosed()
		if v.page != p {
			s.mu.Unlock()
			return
		}
		cleanup := v.detachLocked()
		s.mu.Unlock()
		cleanup()
		v.send(map[string]string{"t": "detached", "tab": tab})
		return
	}
	if v.closed || v.page != p || generation != v.generation {
		s.mu.Unlock()
		conn.Close()
		p.markClosed()
		return
	}
	p.conn, p.open = conn, true
	s.mu.Unlock()
	v.send(map[string]string{"t": "attached", "tab": tab})
	go v.readPage(p)
}

func (v *viewer) readPage(p *page) {
	for {
		_, data, err := p.conn.ReadMessage()
		if err != nil {
			break
		}
		v.fromPage(data, p)
	}
	s := v.s
	s.mu.Lock()
	p.open = false
	p.markClosed()
	current := v.page == p
	cleanup := func() {}
	if current {
		cleanup = v.detachLocked()
	}
	s.mu.Unlock()
	cleanup()
	if current {
		v.send(map[string]string{"t": "detached", "tab": p.tab})
	}
}

// detachLocked forgets the viewer's tab and returns what to do once s.mu is
// released: close the page socket and, when this viewer set the tab's size,
// hand the size back to the newest remaining viewer once Chromium has
// cleared it.
func (v *viewer) detachLocked() func() {
	v.generation++
	p, tab, viewport := v.page, v.tab, v.viewport
	v.page, v.tab, v.viewport = nil, "", nil
	v.viewportOrder = 0
	v.held = nil
	v.hasFrameSize = false
	if p == nil {
		return func() {}
	}
	conn := p.conn
	return func() {
		if viewport != nil && conn != nil {
			go func() {
				<-p.closed
				v.s.restoreViewport(tab)
			}()
		}
		if conn != nil {
			conn.Close()
		}
	}
}

// viewportOwnerLocked is the newest viewer of tab with a size and an open
// page: a page has one layout viewport, and the latest attachment sets it.
func (s *Service) viewportOwnerLocked(tab string) *viewer {
	var owner *viewer
	for v := range s.viewers {
		if v.tab != tab || v.viewport == nil || v.page == nil || !v.page.open {
			continue
		}
		if owner == nil || v.viewportOrder > owner.viewportOrder {
			owner = v
		}
	}
	return owner
}

func (s *Service) restoreViewport(tab string) {
	s.mu.Lock()
	owner := s.viewportOwnerLocked(tab)
	if owner == nil {
		s.mu.Unlock()
		return
	}
	command := pageCommand(owner.allocateID(), "Emulation.setDeviceMetricsOverride", owner.viewport)
	conn := owner.page.conn
	s.mu.Unlock()
	_ = conn.WriteMessage(websocket.Text, command)
}

// allocateID returns a service-owned command id. s.mu must be held.
func (v *viewer) allocateID() int64 {
	id := v.nextID
	v.nextID++
	return id
}

// forward sends one of the drawer's DevTools commands to its page.
func (v *viewer) forward(raw json.RawMessage) {
	var message struct {
		ID     *float64        `json:"id"`
		Method *string         `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if json.Unmarshal(raw, &message) != nil || message.ID == nil || message.Method == nil {
		return
	}
	if *message.ID != math.Trunc(*message.ID) || *message.ID <= 0 || *message.ID >= serverIDs {
		return
	}
	params := bytes.TrimSpace(message.Params)
	if len(params) == 0 || string(params) == "null" {
		params = []byte("{}")
	} else if params[0] != '{' && params[0] != '[' {
		return
	}
	id := int64(*message.ID)
	method := *message.Method
	if !drawerMethods[method] {
		v.replyError(id, "Unsupported drawer command.")
		return
	}
	s := v.s
	s.mu.Lock()
	p := v.page
	if p == nil || !p.open {
		s.mu.Unlock()
		v.replyError(id, "Not connected.")
		return
	}
	if method == "Emulation.setDeviceMetricsOverride" {
		v.viewport = append(json.RawMessage(nil), params...)
		if s.viewportOwnerLocked(v.tab) != v {
			s.mu.Unlock()
			reply := cdpReply{T: "cdp"}
			reply.M.ID = id
			reply.M.Result = &struct{}{}
			v.send(reply)
			return
		}
	}
	conn := p.conn
	s.mu.Unlock()
	_ = conn.WriteMessage(websocket.Text, pageCommand(id, method, params))
}

func (v *viewer) replyError(id int64, text string) {
	reply := cdpReply{T: "cdp"}
	reply.M.ID = id
	reply.M.Error = &struct {
		Message string `json:"message"`
	}{text}
	v.send(reply)
}

// fromPage handles one message from the attached page: screencast frames
// are held for flush, replies to the service's own commands are dropped,
// and everything else is passed to the drawer as it is.
func (v *viewer) fromPage(data []byte, p *page) {
	s := v.s
	s.mu.Lock()
	current := !v.closed && v.page == p
	s.mu.Unlock()
	if !current {
		return
	}
	head := data
	if len(head) > 64 {
		head = head[:64]
	}
	if bytes.Contains(head, []byte(`"Page.screencastFrame"`)) {
		var event struct {
			Params screencastFrame `json:"params"`
		}
		if json.Unmarshal(data, &event) != nil {
			return
		}
		s.mu.Lock()
		if v.page == p {
			v.held = append(v.held, event.Params)
		}
		s.mu.Unlock()
		v.flush()
		return
	}
	if id, ok := leadingID(data); ok && id >= serverIDs {
		return
	}
	message := make([]byte, 0, len(data)+16)
	message = append(message, `{"t":"cdp","m":`...)
	message = append(message, data...)
	message = append(message, '}')
	v.write(websocket.Text, message)
}

// leadingID reads the id of a message that starts with {"id":<digits>.
func leadingID(data []byte) (int64, bool) {
	rest, found := bytes.CutPrefix(data, []byte(`{"id":`))
	if !found {
		return 0, false
	}
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	id, err := strconv.ParseInt(string(rest[:end]), 10, 64)
	return id, err == nil
}

// flush sends the newest held frame when the window allows. At most the
// window's frames are on the wire; the newest waits and older ones are
// acknowledged unseen, so a slow link never builds a backlog.
func (v *viewer) flush() {
	v.flushMu.Lock()
	defer v.flushMu.Unlock()
	s := v.s
	s.mu.Lock()
	window := 1
	if v.ackMs > 0 && v.ackMs < fastLinkMs {
		window = fastFrameWindow
	}
	var acknowledge []screencastFrame
	var frame *screencastFrame
	var size any
	if v.inFlight >= window {
		// Two unacknowledged frames pause Chromium's painting until the
		// viewer catches up; anything beyond that is stale.
		for len(v.held) > 2 {
			acknowledge = append(acknowledge, v.held[0])
			v.held = v.held[1:]
		}
	} else if len(v.held) > 0 {
		newest := v.held[len(v.held)-1]
		frame = &newest
		acknowledge = v.held
		v.held = nil
		v.inFlight++
		v.sentAt = append(v.sentAt, time.Now())
		width, height := newest.Metadata.DeviceWidth, newest.Metadata.DeviceHeight
		if !v.hasFrameSize || v.frameWidth != width || v.frameHeight != height {
			v.hasFrameSize, v.frameWidth, v.frameHeight = true, width, height
			size = map[string]any{"t": "frame-viewport", "tab": v.tab, "width": width, "height": height}
		}
	}
	var acks [][]byte
	var pageConn *websocket.Conn
	if v.page != nil && v.page.open {
		pageConn = v.page.conn
		for _, held := range acknowledge {
			acks = append(acks, pageCommand(v.allocateID(), "Page.screencastFrameAck",
				json.RawMessage(`{"sessionId":`+string(held.SessionID)+`}`)))
		}
	}
	s.mu.Unlock()
	for _, ack := range acks {
		_ = pageConn.WriteMessage(websocket.Text, ack)
	}
	if size != nil {
		v.send(size)
	}
	if frame != nil {
		if image, err := base64.StdEncoding.DecodeString(frame.Data); err == nil {
			v.write(websocket.Binary, image)
		}
	}
}

func (v *viewer) close() {
	s := v.s
	s.mu.Lock()
	if v.closed {
		s.mu.Unlock()
		return
	}
	v.closed = true
	cleanup := v.detachLocked()
	delete(s.viewers, v)
	if v.session != nil {
		s.releaseSessionLocked(v.session)
	}
	var discovery *websocket.Conn
	if len(s.viewers) == 0 {
		discovery, s.discovery = s.discovery, nil
	}
	s.mu.Unlock()
	close(v.stopPing)
	cleanup()
	if discovery != nil {
		discovery.Close()
	}
	v.conn.Close()
}

// publishCursor shows an agent's click on every drawer viewing tab.
func (s *Service) publishCursor(tab string, x, y float64) {
	s.mu.Lock()
	var targets []*viewer
	for v := range s.viewers {
		if v.tab == tab && v.page != nil && v.page.open {
			targets = append(targets, v)
		}
	}
	s.mu.Unlock()
	for _, v := range targets {
		v.send(map[string]any{"t": "agent-cursor", "type": "down", "x": x, "y": y})
	}
}

func pageCommand(id int64, method string, params json.RawMessage) []byte {
	encoded, _ := json.Marshal(struct {
		ID     int64           `json:"id"`
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}{id, method, params})
	return encoded
}
