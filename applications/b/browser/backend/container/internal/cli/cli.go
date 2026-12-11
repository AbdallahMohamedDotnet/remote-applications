// Package cli is the `browser` command: agents' and terminals' control of the
// shared Chromium. It finds tabs through the Browser service and drives the
// chosen tab over DevTools directly.
package cli

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"futrx.local/catalog/applications/browser/backend/container/internal/devtools"
	"futrx.local/catalog/applications/browser/backend/container/internal/screenshot"
)

// Usage is the command's help text.
const Usage = `Usage: browser [--viewer ID] [--tab ID] <command>
  tabs                          List open tabs
  open URL                      Open a URL in a new tab (also: browser URL)
  goto URL                      Navigate the tab
  elements                      List clickable and editable elements with their centres
  click X Y                     Move the cursor to a point and click
  click --text TEXT             Click the element whose text or label matches
  click --selector CSS          Click the first element matching a selector
  fill (--text TEXT | --selector CSS | X Y) -- VALUE
                                Click a field, clear it and type VALUE
  type VALUE                    Type into the focused element
  key NAME                      Press a key: Enter, Tab, Escape, Backspace, ArrowDown...
  scroll DY [X Y]               Scroll at a point (default viewport centre)
  text                          Print the page's visible text
  screenshot [NAME.png]         Save a viewport PNG under /tmp/browser
  Use --screenshot before click or fill to capture the result`

const (
	serviceTimeout = 5 * time.Second
	cursorTimeout  = 500 * time.Millisecond
	callTimeout    = 60 * time.Second
	captureDelay   = 250 * time.Millisecond
)

// Environment is what the command reads from its environment.
type Environment struct {
	ServicePort int
	CDPPort     int
	// ViewerID defaults the tab to the one a chat's sender has selected.
	ViewerID string
}

// Run executes one command and returns its exit status.
func Run(ctx context.Context, args []string, env Environment, stdout, stderr io.Writer) int {
	c, err := parse(args, env)
	if err == nil {
		c.stdout = stdout
		err = c.run(ctx)
	}
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 1
	}
	return 0
}

type command struct {
	tabID    string
	viewerID string
	capture  bool
	name     string
	rest     []string
	service  string
	endpoint *devtools.Endpoint
	client   *http.Client
	stdout   io.Writer
}

// parse reads the global flags, which may appear anywhere, then the command.
func parse(args []string, env Environment) (*command, error) {
	args = append([]string(nil), args...)
	option := func(name string) (string, bool, error) {
		for index, arg := range args {
			if arg != name {
				continue
			}
			if index+1 >= len(args) || args[index+1] == "" || strings.HasPrefix(args[index+1], "--") {
				return "", false, fmt.Errorf("Provide an ID after %s.", name)
			}
			value := args[index+1]
			args = append(args[:index], args[index+2:]...)
			return value, true, nil
		}
		return "", false, nil
	}
	tabID, _, err := option("--tab")
	if err != nil {
		return nil, err
	}
	viewerID, hasViewer, err := option("--viewer")
	if err != nil {
		return nil, err
	}
	legacyViewer, hasLegacy, err := option("--context")
	if err != nil {
		return nil, err
	}
	switch {
	case hasViewer:
	case hasLegacy:
		viewerID = legacyViewer
	default:
		viewerID = env.ViewerID
	}
	c := &command{
		tabID:    tabID,
		viewerID: viewerID,
		service:  "http://127.0.0.1:" + strconv.Itoa(env.ServicePort),
		endpoint: devtools.NewEndpoint(env.CDPPort),
		client:   &http.Client{Timeout: serviceTimeout},
	}
	if len(args) > 0 && args[0] == "--screenshot" {
		c.capture = true
		args = args[1:]
	}
	if len(args) > 0 {
		c.name, c.rest = args[0], args[1:]
	}
	// `browser URL` opens it, so BROWSER=browser works for programs that
	// open links.
	if isWebAddress(c.name) {
		c.name, c.rest = "open", args
	}
	return c, nil
}

func isWebAddress(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func (c *command) run(ctx context.Context) error {
	switch c.name {
	case "", "help":
		fmt.Fprintln(c.stdout, Usage)
		return nil
	case "tabs":
		tabs, err := c.pages(ctx)
		if err != nil {
			return err
		}
		for _, tab := range tabs {
			title := tab.Title
			if title == "" {
				title = "(untitled)"
			}
			fmt.Fprintf(c.stdout, "%s  %s  %s\n", tab.ID, title, tab.URL)
		}
		return nil
	case "open":
		return c.open(ctx)
	}
	tabs, err := c.pages(ctx)
	if err != nil {
		return err
	}
	var tab *pageInfo
	for index := range tabs {
		if c.tabID == "" || tabs[index].ID == c.tabID {
			tab = &tabs[index]
			break
		}
	}
	if tab == nil {
		if c.tabID != "" {
			return errors.New("No tab with that id.")
		}
		return errors.New("No tab is open.")
	}
	session, err := c.attach(ctx, tab.ID)
	if err != nil {
		return err
	}
	defer session.Close()
	t := &target{id: tab.ID, session: session, command: c}
	// Pointer events only reach a page that has focus.
	if c.name != "text" && c.name != "elements" {
		if err := t.call(ctx, "Page.bringToFront", nil, nil); err != nil {
			return err
		}
	}
	if err := c.perform(ctx, t); err != nil {
		return err
	}
	if c.capture {
		time.Sleep(captureDelay)
		if err := t.screenshot(ctx, ""); err != nil {
			return fmt.Errorf("The %s completed, but the screenshot failed: %w", c.name, err)
		}
	}
	return nil
}

func (c *command) perform(ctx context.Context, t *target) error {
	switch c.name {
	case "goto":
		address, err := webAddress(first(c.rest))
		if err != nil {
			return err
		}
		var result struct {
			ErrorText string `json:"errorText"`
		}
		if err := t.call(ctx, "Page.navigate", map[string]string{"url": address}, &result); err != nil {
			return err
		}
		if result.ErrorText != "" {
			return errors.New(result.ErrorText)
		}
	case "elements":
		var listing string
		if err := t.evaluate(ctx, elementsScript, false, &listing); err != nil {
			return err
		}
		fmt.Fprintln(c.stdout, listing)
	case "click":
		return t.click(ctx, c.rest)
	case "fill":
		return t.fill(ctx, c.rest)
	case "type":
		return t.typeText(ctx, strings.Join(c.rest, " "))
	case "key":
		return t.press(ctx, first(c.rest))
	case "scroll":
		return t.scroll(ctx, c.rest)
	case "text":
		var text string
		if err := t.evaluate(ctx, "document.body.innerText", false, &text); err != nil {
			return err
		}
		fmt.Fprintln(c.stdout, text)
	case "screenshot":
		return t.screenshot(ctx, first(c.rest))
	default:
		return errors.New("Unknown command.\n" + Usage)
	}
	return nil
}

func (c *command) open(ctx context.Context) error {
	address := first(c.rest)
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme == "" {
		return errors.New("Invalid URL")
	}
	request := map[string]string{"action": "new", "value": parsed.String()}
	if c.tabID != "" {
		request["id"] = c.tabID
	}
	body, _ := json.Marshal(request)
	var created struct {
		ID string `json:"id"`
	}
	if err := c.serviceCall(ctx, http.MethodPost, "/api/action", body, &created); err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, created.ID)
	return nil
}

type pageInfo struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

func (c *command) pages(ctx context.Context) ([]pageInfo, error) {
	query := url.Values{}
	if c.viewerID != "" {
		query.Set("viewerId", c.viewerID)
		query.Set("context", c.viewerID) // Older Browser services read this parameter.
	}
	if c.tabID != "" {
		query.Set("tab", c.tabID)
	}
	var tabs []pageInfo
	err := c.serviceCall(ctx, http.MethodGet, "/api/tabs?"+query.Encode(), nil, &tabs)
	return tabs, err
}

func (c *command) serviceCall(ctx context.Context, method, path string, body []byte, into any) error {
	var reader io.Reader
	if body != nil {
		reader = strings.NewReader(string(body))
	}
	request, err := http.NewRequestWithContext(ctx, method, c.service+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(request)
	if err != nil {
		return errors.New("Browser service is offline. Open the Browser drawer once to start it.")
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		var failure struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &failure) == nil && failure.Error != "" {
			return errors.New(failure.Error)
		}
		return errors.New("Browser service rejected the request.")
	}
	return json.Unmarshal(raw, into)
}

func (c *command) attach(ctx context.Context, id string) (*devtools.Session, error) {
	socketURL := c.endpoint.PageSocketURL(id)
	if strings.HasPrefix(id, "ws:") {
		socketURL = id
	}
	session, err := devtools.Dial(ctx, socketURL)
	if err != nil {
		return nil, errors.New("Could not attach to the tab.")
	}
	return session, nil
}

// indicateCursor shows the agent's click in every drawer on the tab. It is a
// courtesy; failures are ignored.
func (c *command) indicateCursor(ctx context.Context, tab string, x, y float64) {
	ctx, cancel := context.WithTimeout(ctx, cursorTimeout)
	defer cancel()
	query := url.Values{"tab": {tab}, "type": {"down"}, "x": {formatNumber(x)}, "y": {formatNumber(y)}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.service+"/api/agent-cursor?"+query.Encode(), nil)
	if err != nil {
		return
	}
	request.Header.Set("X-Browser-Agent", "cursor")
	if response, err := c.client.Do(request); err == nil {
		response.Body.Close()
	}
}

// target is the attached tab.
type target struct {
	id      string
	session *devtools.Session
	command *command
}

func (t *target) call(ctx context.Context, method string, params, result any) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return t.session.Call(ctx, method, params, result)
}

// evaluate runs expression in the page and decodes its value into result.
func (t *target) evaluate(ctx context.Context, expression string, userGesture bool, result any) error {
	var reply struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Exception *struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	err := t.call(ctx, "Runtime.evaluate", map[string]any{
		"expression": expression, "returnByValue": true, "awaitPromise": true, "userGesture": userGesture,
	}, &reply)
	if err != nil {
		return err
	}
	if reply.ExceptionDetails != nil {
		if reply.ExceptionDetails.Exception != nil && reply.ExceptionDetails.Exception.Description != "" {
			return errors.New(reply.ExceptionDetails.Exception.Description)
		}
		return errors.New("Script failed.")
	}
	if result == nil || len(reply.Result.Value) == 0 {
		return nil
	}
	return json.Unmarshal(reply.Result.Value, result)
}

type point struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Date bool    `json:"date"`
}

// locator is how a command names its element: coordinates, visible text or
// a CSS selector.
type locator struct {
	text     string
	selector string
	at       *point
}

func parseLocator(args []string) (locator, error) {
	flag := func(name string) string {
		for index, arg := range args {
			if arg == name && index+1 < len(args) {
				return args[index+1]
			}
		}
		return ""
	}
	if text := flag("--text"); text != "" {
		return locator{text: text}, nil
	}
	if selector := flag("--selector"); selector != "" {
		return locator{selector: selector}, nil
	}
	if len(args) >= 2 {
		x, xErr := parseNumber(args[0])
		y, yErr := parseNumber(args[1])
		if xErr == nil && yErr == nil {
			return locator{at: &point{X: x, Y: y}}, nil
		}
	}
	return locator{}, errors.New("Give X Y, --text or --selector.")
}

func (t *target) locate(ctx context.Context, where locator, fill bool) (point, error) {
	if where.at != nil {
		return *where.at, nil
	}
	var found *point
	if err := t.evaluate(ctx, locateScript(where, fill), false, &found); err != nil {
		return point{}, err
	}
	if found == nil {
		return point{}, errors.New("No matching element on the page.")
	}
	return *found, nil
}

func (t *target) clickAt(ctx context.Context, x, y float64) error {
	events := []map[string]any{
		{"type": "mouseMoved", "x": x, "y": y},
		{"type": "mousePressed", "x": x, "y": y, "button": "left", "buttons": 1, "clickCount": 1},
		{"type": "mouseReleased", "x": x, "y": y, "button": "left", "buttons": 0, "clickCount": 1},
	}
	for _, event := range events {
		if err := t.call(ctx, "Input.dispatchMouseEvent", event, nil); err != nil {
			return err
		}
	}
	t.command.indicateCursor(ctx, t.id, x, y)
	return nil
}

func (t *target) click(ctx context.Context, args []string) error {
	where, err := parseLocator(args)
	if err != nil {
		return err
	}
	at, err := t.locate(ctx, where, false)
	if err != nil {
		return err
	}
	if err := t.clickAt(ctx, at.X, at.Y); err != nil {
		return err
	}
	if !at.Date {
		return nil
	}
	var opened bool
	if err := t.evaluate(ctx, openDatePickerScript(at), true, &opened); err != nil {
		return err
	}
	if !opened {
		return errors.New("Chromium did not open the date picker. Use fill with a YYYY-MM-DD date.")
	}
	return nil
}

func (t *target) fill(ctx context.Context, args []string) error {
	split := -1
	for index, arg := range args {
		if arg == "--" {
			split = index
			break
		}
	}
	if split < 0 {
		return errors.New("Put -- before the value to type.")
	}
	where, err := parseLocator(args[:split])
	if err != nil {
		return err
	}
	at, err := t.locate(ctx, where, true)
	if err != nil {
		return err
	}
	value := strings.Join(args[split+1:], " ")
	if err := t.clickAt(ctx, at.X, at.Y); err != nil {
		return err
	}
	var focused bool
	if err := t.evaluate(ctx, focusedFieldScript(at), false, &focused); err != nil {
		return err
	}
	if !focused {
		return errors.New("The target did not focus an editable field.")
	}
	if set, err := t.setDate(ctx, value); err != nil || set {
		return err
	}
	// Select whatever is in the field so typing replaces it.
	selectAll := map[string]any{
		"type": "rawKeyDown", "key": "a", "code": "KeyA", "windowsVirtualKeyCode": 65,
		"modifiers": 2, "commands": []string{"selectAll"},
	}
	if err := t.call(ctx, "Input.dispatchKeyEvent", selectAll, nil); err != nil {
		return err
	}
	release := map[string]any{"type": "keyUp", "key": "a", "code": "KeyA", "windowsVirtualKeyCode": 65}
	if err := t.call(ctx, "Input.dispatchKeyEvent", release, nil); err != nil {
		return err
	}
	if value == "" {
		return t.press(ctx, "Backspace")
	}
	return t.call(ctx, "Input.insertText", map[string]string{"text": value}, nil)
}

// setDate fills a focused date field, which ignores typed text. It reports
// whether the focused element was one.
func (t *target) setDate(ctx context.Context, value string) (bool, error) {
	var set bool
	err := t.evaluate(ctx, setDateScript(value), false, &set)
	return set, err
}

func (t *target) typeText(ctx context.Context, value string) error {
	if set, err := t.setDate(ctx, value); err != nil || set {
		return err
	}
	return t.call(ctx, "Input.insertText", map[string]string{"text": value}, nil)
}

type key struct {
	code int
	name string
	text string
}

var keys = map[string]key{
	"Enter": {13, "Enter", "\r"}, "Tab": {9, "Tab", ""}, "Escape": {27, "Escape", ""},
	"Backspace": {8, "Backspace", ""}, "Delete": {46, "Delete", ""},
	"ArrowUp": {38, "ArrowUp", ""}, "ArrowDown": {40, "ArrowDown", ""},
	"ArrowLeft": {37, "ArrowLeft", ""}, "ArrowRight": {39, "ArrowRight", ""},
	"Home": {36, "Home", ""}, "End": {35, "End", ""}, "PageUp": {33, "PageUp", ""},
	"PageDown": {34, "PageDown", ""}, "Space": {32, "Space", " "},
}

// keyNames lists the keys in the order the help text gives them.
var keyNames = []string{"Enter", "Tab", "Escape", "Backspace", "Delete", "ArrowUp", "ArrowDown",
	"ArrowLeft", "ArrowRight", "Home", "End", "PageUp", "PageDown", "Space"}

func (t *target) press(ctx context.Context, name string) error {
	entry, ok := keys[name]
	if !ok {
		return errors.New("Unknown key. Use one of: " + strings.Join(keyNames, ", "))
	}
	keyValue := entry.name
	if keyValue == "Space" {
		keyValue = " "
	}
	down := map[string]any{"type": "rawKeyDown", "key": keyValue, "code": entry.name, "windowsVirtualKeyCode": entry.code}
	if entry.text != "" {
		down["type"] = "keyDown"
		down["text"] = entry.text
	}
	if err := t.call(ctx, "Input.dispatchKeyEvent", down, nil); err != nil {
		return err
	}
	up := map[string]any{"type": "keyUp", "key": keyValue, "code": entry.name, "windowsVirtualKeyCode": entry.code}
	return t.call(ctx, "Input.dispatchKeyEvent", up, nil)
}

type viewport struct {
	PageX        float64 `json:"pageX"`
	PageY        float64 `json:"pageY"`
	ClientWidth  float64 `json:"clientWidth"`
	ClientHeight float64 `json:"clientHeight"`
}

func (t *target) viewport(ctx context.Context) (viewport, error) {
	var metrics struct {
		CSSVisualViewport viewport `json:"cssVisualViewport"`
	}
	err := t.call(ctx, "Page.getLayoutMetrics", nil, &metrics)
	return metrics.CSSVisualViewport, err
}

func (t *target) scroll(ctx context.Context, args []string) error {
	dy, err := parseNumber(first(args))
	if err != nil {
		return errors.New("Give a scroll distance in pixels.")
	}
	view, err := t.viewport(ctx)
	if err != nil {
		return err
	}
	x, y := view.ClientWidth/2, view.ClientHeight/2
	if len(args) > 1 {
		if x, err = parseNumber(args[1]); err != nil {
			return errors.New("Give valid X Y coordinates.")
		}
	}
	if len(args) > 2 {
		if y, err = parseNumber(args[2]); err != nil {
			return errors.New("Give valid X Y coordinates.")
		}
	}
	return t.call(ctx, "Input.dispatchMouseEvent",
		map[string]any{"type": "mouseWheel", "x": x, "y": y, "deltaX": 0, "deltaY": dy}, nil)
}

// screenshot saves the visible viewport at CSS-pixel scale.
func (t *target) screenshot(ctx context.Context, name string) error {
	view, err := t.viewport(ctx)
	if err != nil {
		return err
	}
	var scale float64
	if err := t.evaluate(ctx, "1 / devicePixelRatio", false, &scale); err != nil {
		return err
	}
	var capture struct {
		Data string `json:"data"`
	}
	err = t.call(ctx, "Page.captureScreenshot", map[string]any{
		"format": "png", "captureBeyondViewport": false,
		"clip": map[string]float64{"x": view.PageX, "y": view.PageY, "width": view.ClientWidth, "height": view.ClientHeight, "scale": scale},
	}, &capture)
	if err != nil {
		return err
	}
	png, err := base64.StdEncoding.DecodeString(capture.Data)
	if err != nil {
		return err
	}
	file, err := screenshot.Save(png, name)
	if err != nil {
		return err
	}
	fmt.Fprintln(t.command.stdout, file)
	return nil
}

// webAddress accepts only http and https addresses.
func webAddress(value string) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" {
		return "", errors.New("Invalid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("Enter an HTTP or HTTPS address.")
	}
	return parsed.String(), nil
}

func parseNumber(value string) (float64, error) {
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, errors.New("not a number")
	}
	return number, nil
}

func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
