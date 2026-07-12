package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"group.rxcloud/capa/pkg/runtime"

	log "github.com/sirupsen/logrus"
)

type runtimeLifecycle interface {
	Done() <-chan struct{}
	Shutdown() error
}

func main() {
	appID := flag.String("app-id", "capa-app", "application identifier")
	env := flag.String("env", "local", "application environment")
	cloud := flag.String("cloud", "local", "cloud provider identifier")
	listenAddress := flag.String("listen-address", "127.0.0.1", "gRPC API listen address")
	port := flag.Int("port", 3500, "gRPC API port")
	callbackPort := flag.Int("callback-port", 3501, "application callback port")
	shutdownTimeout := flag.Duration("shutdown-timeout", 10*time.Second, "graceful shutdown timeout")
	flag.Parse()

	rt := runtime.NewCapaRuntime(&runtime.CapaRuntimeConfig{
		AppManagement: &runtime.AppConfig{
			AppId: *appID,
			Env:   *env,
			Cloud: *cloud,
		},
		SidecarManagement: &runtime.SidecarConfig{
			APIListenAddresses:       []string{*listenAddress},
			RuntimePort:              *port,
			RuntimeCallbackPort:      *callbackPort,
			GracefulShutdownDuration: *shutdownTimeout,
		},
	})
	if err := rt.Run(); err != nil {
		log.Fatalf("failed to start Capa Runtime: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	defer signal.Stop(stop)
	if err := waitForShutdown(rt, stop); err != nil {
		log.Errorf("failed to stop Capa Runtime cleanly: %v", err)
	}
}

func waitForShutdown(rt runtimeLifecycle, stop <-chan os.Signal) error {
	select {
	case <-stop:
	case <-rt.Done():
	}
	return rt.Shutdown()
}
