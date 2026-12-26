package server

import (
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	todoregistrar "github.com/alichz2001/gombrella/services/todo/pkg/registrar"
)

// EventsServer marks that every module's event handlers are registered on the events router.
type EventsServer struct{}

func EventsServerFinalInjector(_ todoregistrar.TodoOutbox, _ profileregistrar.ProfileEvents) EventsServer {
	return EventsServer{}
}
