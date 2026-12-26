// Package eventbus is the transactional-outbox event bus core.
package eventbus

import (
	"google.golang.org/protobuf/proto"

	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
)

// Event is a proto message carrying EventMetadata as field 1.
type Event interface {
	proto.Message
	GetMetadata() *sharev1.EventMetadata
}
