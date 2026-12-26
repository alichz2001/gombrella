package main_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alichz2001/gombrella/pkg/service_nats_deligator/natsrpc"
	"github.com/alichz2001/gombrella/services/profile/api"
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	natsrpcv1 "github.com/alichz2001/gombrella/services/profile/pkg/nats_rpc/v1"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/nats-io/nats.go"
	"google.golang.org/protobuf/proto"
)

type profileServer struct {
	v1.UnimplementedProfileServiceServer
}

func (profileServer) GetProfile(_ context.Context, in *v1.GetProfileRequest) (*api.Profile, error) {
	if in.Id != "1" {
		return nil, kerrors.NotFound("PROFILE_NOT_FOUND", "no such profile")
	}
	return &api.Profile{Id: in.Id}, nil
}

func refuse(nats.Header, []byte, proto.Message) error { return errors.New("refused by decoder") }

// TestGeneratedRoundTrip calls through the generated profile code. It needs
// `task generate` to have run, and TEST_NATS_URL=nats://127.0.0.1:4223.
func TestGeneratedRoundTrip(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("TEST_NATS_URL not set")
	}
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	_, cleanup, err := natsrpcv1.NewProfileServiceNATSServer(nc, profileServer{}, natsrpc.Pool{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := natsrpcv1.NewProfileServiceNATSClient(nc, nil)
	got, err := client.GetProfile(ctx, &v1.GetProfileRequest{Id: "1"})
	if err != nil || got.Id != "1" {
		t.Fatalf("GetProfile = %v, %v", got, err)
	}
	if _, err := client.GetProfile(ctx, &v1.GetProfileRequest{Id: "2"}); kerrors.Reason(err) != "PROFILE_NOT_FOUND" {
		t.Fatalf("error = %v, want PROFILE_NOT_FOUND", err)
	}
	// The generated client reads replies with the decoder it was built with.
	_, err = natsrpcv1.NewProfileServiceNATSClient(nc, refuse).GetProfile(ctx, &v1.GetProfileRequest{Id: "1"})
	if !errors.Is(err, natsrpc.ErrInternal) || !strings.Contains(err.Error(), "refused by decoder") {
		t.Fatalf("client decoder: %v", err)
	}
	// So does the generated server with requests.
	cleanup()
	_, cleanupRefusing, err := natsrpcv1.NewProfileServiceNATSServer(nc, profileServer{}, natsrpc.Pool{}, refuse)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanupRefusing()
	_, err = client.GetProfile(ctx, &v1.GetProfileRequest{Id: "1"})
	if !errors.Is(err, natsrpc.ErrBadRequest) || !strings.Contains(err.Error(), "refused by decoder") {
		t.Fatalf("server decoder: %v", err)
	}
}
