package eventbus

import (
	"context"
	"log/slog"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

// Router adapts a watermill router to kratos transport.Server.
type Router struct{ *message.Router }

func NewRouter(logger *slog.Logger) (*Router, error) {
	r, err := message.NewRouter(message.RouterConfig{}, watermill.NewSlogLogger(logger))
	if err != nil {
		return nil, err
	}
	return &Router{r}, nil
}

// Start blocks until the router stops.
func (r *Router) Start(ctx context.Context) error { return r.Run(ctx) }

func (r *Router) Stop(context.Context) error { return r.Close() }
