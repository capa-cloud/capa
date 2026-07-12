package grpc

import (
	"context"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"group.rxcloud/capa/pkg/actors"
	runtimev1pb "group.rxcloud/capa/pkg/proto/runtime/v1"
)

var errActorAPINotImplemented = status.Error(codes.Unimplemented, "actor runtime is not implemented")

// API is the gRPC interface for the Dapr gRPC API. It implements both the internal and external proto definitions.
type API interface {
	runtimev1pb.RuntimeServer

	SetActorRuntime(actor actors.Actors)
}

type api struct {
	runtimev1pb.UnimplementedRuntimeServer

	id               string
	appProtocol      string
	extendedMetadata sync.Map

	actor actors.Actors

	shutdown func()
}

// NewAPI returns a new gRPC API.
func NewAPI(
	appID string,
	actor actors.Actors,
	shutdown func(),
) API {
	return &api{
		actor:    actor,
		id:       appID,
		shutdown: shutdown,
	}
}

func (a *api) RegisterActorTimer(ctx context.Context, in *runtimev1pb.RegisterActorTimerRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) UnregisterActorTimer(ctx context.Context, in *runtimev1pb.UnregisterActorTimerRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) RegisterActorReminder(ctx context.Context, in *runtimev1pb.RegisterActorReminderRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) UnregisterActorReminder(ctx context.Context, in *runtimev1pb.UnregisterActorReminderRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) RenameActorReminder(ctx context.Context, in *runtimev1pb.RenameActorReminderRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) GetActorState(ctx context.Context, in *runtimev1pb.GetActorStateRequest) (*runtimev1pb.GetActorStateResponse, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) ExecuteActorStateTransaction(ctx context.Context, in *runtimev1pb.ExecuteActorStateTransactionRequest) (*emptypb.Empty, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) InvokeActor(ctx context.Context, in *runtimev1pb.InvokeActorRequest) (*runtimev1pb.InvokeActorResponse, error) {
	return nil, errActorAPINotImplemented
}

func (a *api) SetActorRuntime(actor actors.Actors) {
	a.actor = actor
}

func (a *api) GetMetadata(ctx context.Context, in *emptypb.Empty) (*runtimev1pb.GetMetadataResponse, error) {
	temp := make(map[string]string)

	// Copy synchronously so it can be serialized to JSON.
	a.extendedMetadata.Range(func(key, value interface{}) bool {
		temp[key.(string)] = value.(string)
		return true
	})
	response := &runtimev1pb.GetMetadataResponse{
		ExtendedMetadata: temp,
	}
	return response, nil
}

// SetMetadata Sets value in extended metadata of the sidecar.
func (a *api) SetMetadata(ctx context.Context, in *runtimev1pb.SetMetadataRequest) (*emptypb.Empty, error) {
	a.extendedMetadata.Store(in.Key, in.Value)
	return &emptypb.Empty{}, nil
}

// Shutdown the sidecar.
func (a *api) Shutdown(ctx context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	go a.shutdown()
	return &emptypb.Empty{}, nil
}
