package grpc

import (
	"fmt"
	"io"
	"net"

	log "github.com/sirupsen/logrus"
	grpc_go "google.golang.org/grpc"
	runtimev1pb "group.rxcloud/capa/pkg/proto/runtime/v1"
)

// Server is an interface for the dapr gRPC server.
type Server interface {
	io.Closer
	StartNonBlocking() error
	Stop()
}
type server struct {
	api    API
	config ServerConfig

	servers []*grpc_go.Server
}

// NewAPIServer returns a new user facing gRPC API server.
func NewAPIServer(api API, config ServerConfig) Server {
	return &server{
		api:    api,
		config: config,
	}
}

// StartNonBlocking starts a new server in a goroutine.
func (s *server) StartNonBlocking() error {
	var listeners []net.Listener
	for _, apiListenAddress := range s.config.APIListenAddresses {
		l, err := net.Listen("tcp", fmt.Sprintf("%s:%v", apiListenAddress, s.config.Port))
		if err != nil {
			log.Warnf("Failed to listen on %v:%v with error: %v", apiListenAddress, s.config.Port, err)
		} else {
			listeners = append(listeners, l)
		}
	}

	if len(listeners) == 0 {
		return fmt.Errorf("could not listen on any endpoint")
	}

	for _, listener := range listeners {
		// server is created in a loop because each instance
		// has a handle on the underlying listener.
		server, err := s.getGRPCServer()
		if err != nil {
			return err
		}
		s.servers = append(s.servers, server)

		go func(server *grpc_go.Server, l net.Listener) {
			if err := server.Serve(l); err != nil {
				log.Errorf("gRPC serve error: %v", err)
			}
		}(server, listener)
	}
	return nil
}

func (s *server) getGRPCServer() (*grpc_go.Server, error) {
	server := grpc_go.NewServer()
	runtimev1pb.RegisterRuntimeServer(server, s.api)
	return server, nil
}

func (s *server) Close() error {
	for _, server := range s.servers {
		// This calls `Close()` on the underlying listener.
		server.GracefulStop()
	}

	return nil
}

func (s *server) Stop() {
	for _, server := range s.servers {
		server.Stop()
	}
}
