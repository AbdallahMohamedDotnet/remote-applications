// Package greetings owns Hello Permissions' backend: the greeting routes, the
// persisted visit counter, and the permission checks that guard the counter.
package greetings

import (
	"encoding/json"
	"fmt"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

const (
	greetingsPublisher = "greetings"
	greetedEvent       = "greeted"
	greetedVersion     = 1
)

// Events is the business event the API can trigger, independent of Remote's
// runtime transport.
type Events interface {
	Greeted(visits int) error
}

// Publisher submits events to the greetings publisher that Remote creates from
// application.json.
type Publisher struct {
	events applications.EventEmitter
}

var _ Events = (*Publisher)(nil)

func NewPublisher(events applications.EventEmitter) *Publisher {
	return &Publisher{events: events}
}

func (p *Publisher) Greeted(visits int) error {
	if p.events == nil {
		return fmt.Errorf("application event runtime is unavailable")
	}
	payload, err := json.Marshal(map[string]int{"visits": visits})
	if err != nil {
		return fmt.Errorf("encode greeted event: %w", err)
	}
	return p.events.Emit(applications.Publication{
		Publisher: greetingsPublisher,
		Event:     greetedEvent,
		Version:   greetedVersion,
		Payload:   payload,
	})
}
