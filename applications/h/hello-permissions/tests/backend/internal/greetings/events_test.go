package greetings

import (
	"errors"
	"testing"

	"github.com/futrx-com/remote.futrx.com/pkg/applications"
)

type emitterStub struct {
	got applications.Publication
	err error
}

func (e *emitterStub) Emit(p applications.Publication) error {
	e.got = p
	return e.err
}

func TestPublisherEmitsGreetedEvent(t *testing.T) {
	stub := &emitterStub{}
	if err := NewPublisher(stub).Greeted(3); err != nil {
		t.Fatal(err)
	}
	if stub.got.Publisher != "greetings" || stub.got.Event != "greeted" ||
		stub.got.Version != 1 || string(stub.got.Payload) != `{"visits":3}` {
		t.Fatalf("publication = %+v", stub.got)
	}
}

func TestPublisherReportsMissingRuntimeAndEmitFailure(t *testing.T) {
	if err := NewPublisher(nil).Greeted(1); err == nil {
		t.Fatal("nil runtime emitted")
	}
	if err := NewPublisher(&emitterStub{err: errors.New("down")}).Greeted(1); err == nil {
		t.Fatal("emit failure was swallowed")
	}
}
