package eventbus

import (
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
)

const metadataFullName = "share.event.v1.EventMetadata"

// Options returns the (event) option of ev; it errors when missing or topic is empty.
func Options(ev proto.Message) (*sharev1.EventOptions, error) {
	md := ev.ProtoReflect().Descriptor()
	o, _ := proto.GetExtension(md.Options(), sharev1.E_Event).(*sharev1.EventOptions)
	if o == nil {
		return nil, fmt.Errorf("eventbus: %s has no (event) option", md.FullName())
	}
	if o.GetTopic() == "" {
		return nil, fmt.Errorf("eventbus: %s has an empty event topic", md.FullName())
	}
	return o, nil
}

// ttl parses the option ttl; empty means 0 (never expires).
func ttl(o *sharev1.EventOptions) (time.Duration, error) {
	if o.GetTtl() == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(o.GetTtl())
	if err == nil && d < 0 {
		err = errors.New("negative")
	}
	return d, err
}

// Validate checks that the prototype is a well-formed event message.
func Validate(prototype proto.Message) error {
	o, err := Options(prototype)
	if err != nil {
		return err
	}
	md := prototype.ProtoReflect().Descriptor()
	if _, err := ttl(o); err != nil {
		return fmt.Errorf("eventbus: %s has invalid ttl %q: %w", md.FullName(), o.GetTtl(), err)
	}
	f := md.Fields().ByNumber(1)
	if f == nil || f.Name() != "metadata" || f.Message() == nil || string(f.Message().FullName()) != metadataFullName {
		return fmt.Errorf("eventbus: %s must have `%s metadata = 1`", md.FullName(), metadataFullName)
	}
	return nil
}
