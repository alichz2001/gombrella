package server

import (
	"testing"

	"github.com/alichz2001/gombrella/internal/conf"
)

// An empty URL would make the client fall back to localhost:4222, whatever runs there.
func TestNewNATSConnRequiresURL(t *testing.T) {
	if _, _, err := NewNATSConn(&conf.Events{}); err == nil {
		t.Fatal("want error without events.nats.url")
	}
}
