package server

import (
	"errors"
	"fmt"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/pkg/service_nats_deligator/natsrpc"
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	"github.com/nats-io/nats.go"
)

// NewNATSConn connects to the NATS server that carries calls between services.
// Wire calls it only when a provider set in use needs the connection.
func NewNATSConn(c *conf.Events) (*nats.Conn, func(), error) {
	url := c.GetNats().GetUrl()
	if url == "" {
		return nil, nil, errors.New("events.nats.url is required: services call each other over NATS")
	}
	// Retry for as long as the app runs; by default the client gives up after about two minutes.
	nc, err := nats.Connect(url, nats.Name("gombrella-rpc"), nats.MaxReconnects(-1))
	if err != nil {
		return nil, nil, fmt.Errorf("connect to nats: %w", err)
	}
	return nc, nc.Close, nil
}

// NewNATSPool reads the worker pool settings from server.nats.
func NewNATSPool(c *conf.Server) natsrpc.Pool {
	return natsrpc.Pool{Workers: int(c.GetNats().GetWorkers()), Backlog: int(c.GetNats().GetBacklog())}
}

// NewNATSDecoder reads what arrives over NATS: requests on the serving side,
// replies on the calling side. Return your own natsrpc.Decoder to change it.
func NewNATSDecoder() natsrpc.Decoder {
	return natsrpc.DecodeProto
}

// NATSServer marks that every module's services are listening on NATS.
type NATSServer struct{}

func NATSServerFinalInjector(_ profileregistrar.ProfileNATS) NATSServer {
	return NATSServer{}
}
