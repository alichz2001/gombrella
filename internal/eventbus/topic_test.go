package eventbus

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/alichz2001/gombrella/internal/eventbus/testdata"
	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

func TestValidateAcceptsTodoEvents(t *testing.T) {
	for _, m := range []proto.Message{&todoeventv1.TodoCreatedEvent{}, &todoeventv1.TodoUpdatedEvent{}, &todoeventv1.TodoDeletedEvent{}} {
		if err := Validate(m); err != nil {
			t.Errorf("%T: %v", m, err)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	for _, m := range []proto.Message{&sharev1.EventMetadata{}, &emptypb.Empty{}, &testdata.BadEvent{}} {
		if err := Validate(m); err == nil {
			t.Errorf("%T: expected error", m)
		}
	}
}
