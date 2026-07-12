package grpc

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	runtimev1pb "group.rxcloud/capa/pkg/proto/runtime/v1"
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

func TestActorAPIsReturnUnimplemented(t *testing.T) {
	api := NewAPI("test-app", nil, func() {})
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "register timer",
			call: func() error {
				_, err := api.RegisterActorTimer(context.Background(), &runtimev1pb.RegisterActorTimerRequest{})
				return err
			},
		},
		{
			name: "unregister timer",
			call: func() error {
				_, err := api.UnregisterActorTimer(context.Background(), &runtimev1pb.UnregisterActorTimerRequest{})
				return err
			},
		},
		{
			name: "register reminder",
			call: func() error {
				_, err := api.RegisterActorReminder(context.Background(), &runtimev1pb.RegisterActorReminderRequest{})
				return err
			},
		},
		{
			name: "unregister reminder",
			call: func() error {
				_, err := api.UnregisterActorReminder(context.Background(), &runtimev1pb.UnregisterActorReminderRequest{})
				return err
			},
		},
		{
			name: "rename reminder",
			call: func() error {
				_, err := api.RenameActorReminder(context.Background(), &runtimev1pb.RenameActorReminderRequest{})
				return err
			},
		},
		{
			name: "get state",
			call: func() error {
				_, err := api.GetActorState(context.Background(), &runtimev1pb.GetActorStateRequest{})
				return err
			},
		},
		{
			name: "execute state transaction",
			call: func() error {
				_, err := api.ExecuteActorStateTransaction(
					context.Background(),
					&runtimev1pb.ExecuteActorStateTransactionRequest{},
				)
				return err
			},
		},
		{
			name: "invoke actor",
			call: func() error {
				_, err := api.InvokeActor(context.Background(), &runtimev1pb.InvokeActorRequest{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := status.Code(tt.call()); got != codes.Unimplemented {
				t.Fatalf("status code = %v, want %v", got, codes.Unimplemented)
			}
		})
	}
}
