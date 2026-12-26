package eventbus

import (
	"context"
	"testing"
	"time"
)

func TestRouterStartStopWithoutHandlers(t *testing.T) {
	r, err := NewRouter(discard)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- r.Start(context.Background()) }()
	<-r.Running()
	stopped := make(chan error, 1)
	go func() { stopped <- r.Stop(context.Background()) }()
	for _, c := range []chan error{stopped, done} {
		select {
		case err := <-c:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout")
		}
	}
}
