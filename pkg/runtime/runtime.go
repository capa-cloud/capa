package runtime

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
	"group.rxcloud/capa/pkg/actors"
	"group.rxcloud/capa/pkg/grpc"
)

type CapaRuntime struct {
	// context
	ctx      context.Context
	cancel   context.CancelFunc
	shutdown sync.Once
	done     chan struct{}
	closeErr error

	// configs
	runtimeConfig *CapaRuntimeConfig

	// actor
	actor actors.Actors

	grpcServer grpc.Server
}

// NewCapaRuntime returns a new runtime with the given runtime config.
func NewCapaRuntime(runtimeConfig *CapaRuntimeConfig) *CapaRuntime {
	ctx, cancel := context.WithCancel(context.Background())
	return &CapaRuntime{
		ctx:           ctx,
		cancel:        cancel,
		done:          make(chan struct{}),
		runtimeConfig: runtimeConfig,
	}
}

// Done is closed after the runtime has completed shutdown.
func (a *CapaRuntime) Done() <-chan struct{} {
	return a.done
}

// Run performs initialization of the runtime with the runtime and global configurations.
func (a *CapaRuntime) Run(opts ...Option) error {
	start := time.Now().UTC()
	if err := validateRuntimeConfig(a.runtimeConfig); err != nil {
		return err
	}

	appConfig := a.runtimeConfig.AppManagement
	log.Infof("[Capa.runtime.args] app id: %s", appConfig.AppId)
	log.Infof("[Capa.runtime.args] app env: %s", appConfig.Env)
	log.Infof("[Capa.runtime.args] app cloud: %s", appConfig.Cloud)
	sidecarConfig := a.runtimeConfig.SidecarManagement
	log.Infof("[Capa.runtime.args] runtime port: %d", sidecarConfig.RuntimePort)
	log.Infof("[Capa.runtime.args] runtime callback port: %d", sidecarConfig.RuntimeCallbackPort)
	log.Infof("[Capa.runtime.args] runtime shutdown duration: %s", sidecarConfig.GracefulShutdownDuration)

	// init options
	var o runtimeOpts
	for _, opt := range opts {
		opt(&o)
	}

	// init runtime
	if err := a.initRuntime(&o); err != nil {
		return err
	}

	duration := time.Since(start).Seconds() * 1000
	log.Infof("[Capa.runtime.Run] capa initialized. Status: Running. Init Elapsed %vms", duration)

	return nil
}

func (a *CapaRuntime) initRuntime(opts *runtimeOpts) error {
	// Create and start external gRPC servers
	grpcAPI := a.getGRPCAPI()

	if err := a.startGRPCAPIServer(grpcAPI, a.runtimeConfig.SidecarManagement.RuntimePort); err != nil {
		return fmt.Errorf("start API gRPC server: %w", err)
	}

	//err = a.initActors()
	//if err != nil {
	//	log.Warnf("failed to init actors: %v", err)
	//} else {
	//	a.daprHTTPAPI.SetActorRuntime(a.actor)
	//	grpcAPI.SetActorRuntime(a.actor)
	//}
	return nil
}

func (a *CapaRuntime) getGRPCAPI() grpc.API {
	return grpc.NewAPI(a.runtimeConfig.AppManagement.AppId, a.actor, func() {
		if err := a.Shutdown(); err != nil {
			log.Errorf("failed to stop Capa Runtime cleanly: %v", err)
		}
	})
}

func (a *CapaRuntime) startGRPCAPIServer(api grpc.API, port int) error {
	serverConf := a.getNewServerConfig(a.runtimeConfig.SidecarManagement.APIListenAddresses, port)
	server := grpc.NewAPIServer(api, serverConf)
	if err := server.StartNonBlocking(); err != nil {
		return err
	}
	a.grpcServer = server
	return nil
}

func (a *CapaRuntime) getNewServerConfig(apiListenAddresses []string, port int) grpc.ServerConfig {
	return grpc.NewServerConfig(a.runtimeConfig.AppManagement.AppId, apiListenAddresses, port)
}

// Shutdown gracefully stops the runtime. If outstanding gRPC calls do not
// finish before the configured timeout, the server is stopped immediately.
func (a *CapaRuntime) Shutdown() error {
	a.shutdown.Do(func() {
		defer close(a.done)
		a.cancel()
		a.stopActor()

		if a.grpcServer == nil {
			return
		}

		duration := a.runtimeConfig.SidecarManagement.GracefulShutdownDuration
		log.Infof("Stopping Capa APIs with a %s graceful shutdown timeout", duration)
		closed := make(chan error, 1)
		go func() {
			closed <- a.grpcServer.Close()
		}()

		if duration <= 0 {
			a.grpcServer.Stop()
			a.closeErr = <-closed
			return
		}

		select {
		case a.closeErr = <-closed:
		case <-time.After(duration):
			log.Warn("Graceful shutdown timed out; stopping Capa APIs immediately")
			a.grpcServer.Stop()
			a.closeErr = <-closed
		}
	})

	<-a.done
	return a.closeErr
}

func (a *CapaRuntime) stopActor() {
	if a.actor != nil {
		log.Info("Shutting down actor")
		//a.actor.Stop()
	}
}

func validateRuntimeConfig(config *CapaRuntimeConfig) error {
	if config == nil {
		return fmt.Errorf("runtime config is required")
	}
	if config.AppManagement == nil {
		return fmt.Errorf("app config is required")
	}
	if config.AppManagement.AppId == "" {
		return fmt.Errorf("app id is required")
	}
	if config.SidecarManagement == nil {
		return fmt.Errorf("sidecar config is required")
	}
	if len(config.SidecarManagement.APIListenAddresses) == 0 {
		return fmt.Errorf("at least one API listen address is required")
	}
	for _, address := range config.SidecarManagement.APIListenAddresses {
		if strings.TrimSpace(address) == "" {
			return fmt.Errorf("API listen addresses cannot be empty")
		}
	}
	if config.SidecarManagement.RuntimePort < 1 || config.SidecarManagement.RuntimePort > 65535 {
		return fmt.Errorf("runtime port must be between 1 and 65535")
	}
	if config.SidecarManagement.RuntimeCallbackPort < 0 || config.SidecarManagement.RuntimeCallbackPort > 65535 {
		return fmt.Errorf("runtime callback port must be between 0 and 65535")
	}
	if config.SidecarManagement.GracefulShutdownDuration < 0 {
		return fmt.Errorf("graceful shutdown duration cannot be negative")
	}
	return nil
}
