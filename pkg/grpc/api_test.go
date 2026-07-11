package grpc

import (
	"context"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
)

func TestShutdownInvokesCallback(t *testing.T) {
	called := make(chan struct{})
	api := NewAPI("test-app", nil, func() { close(called) })

	if _, err := api.Shutdown(context.Background(), &emptypb.Empty{}); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("shutdown callback was not invoked")
	}
}
