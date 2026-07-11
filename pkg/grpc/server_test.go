package grpc

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	grpc_go "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
	runtimev1pb "group.rxcloud/capa/pkg/proto/runtime/v1"
)

func TestServerServesRuntimeAPI(t *testing.T) {
	port := availablePort(t)
	server := NewAPIServer(
		NewAPI("test-app", nil, func() {}),
		NewServerConfig("test-app", []string{"127.0.0.1"}, port),
	)
	if err := server.StartNonBlocking(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close server: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc_go.DialContext(
		ctx,
		net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		grpc_go.WithTransportCredentials(insecure.NewCredentials()),
		grpc_go.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	defer conn.Close()

	client := runtimev1pb.NewRuntimeClient(conn)
	if _, err := client.SetMetadata(ctx, &runtimev1pb.SetMetadataRequest{Key: "region", Value: "local"}); err != nil {
		t.Fatalf("set metadata: %v", err)
	}
	metadata, err := client.GetMetadata(ctx, &emptypb.Empty{})
	if err != nil {
		t.Fatalf("get metadata: %v", err)
	}
	if got := metadata.ExtendedMetadata["region"]; got != "local" {
		t.Fatalf("metadata region = %q, want local", got)
	}
}

func TestServerReturnsErrorWhenNoAddressCanListen(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	server := NewAPIServer(
		NewAPI("test-app", nil, func() {}),
		NewServerConfig("test-app", []string{"127.0.0.1"}, port),
	)
	if err := server.StartNonBlocking(); err == nil {
		t.Fatal("StartNonBlocking() error = nil, want listen error")
	}
}

func availablePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release available port: %v", err)
	}
	return port
}
