package runtime

import (
	"net"
	"testing"
	"time"
)

func TestRuntimeStartsAndShutsDown(t *testing.T) {
	config := validRuntimeConfig(t)
	runtime := NewCapaRuntime(config)
	if err := runtime.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if err := runtime.Shutdown(); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if err := runtime.Shutdown(); err != nil {
		t.Fatalf("second Shutdown() error = %v", err)
	}
}

func TestRuntimeDoneClosesAfterShutdown(t *testing.T) {
	runtime := NewCapaRuntime(validRuntimeConfig(t))
	if err := runtime.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	select {
	case <-runtime.Done():
		t.Fatal("Done() closed before shutdown")
	default:
	}

	if err := runtime.Shutdown(); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	select {
	case <-runtime.Done():
	case <-time.After(time.Second):
		t.Fatal("Done() did not close after shutdown")
	}
}

func TestRuntimeRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *CapaRuntimeConfig
	}{
		{name: "nil config"},
		{name: "missing app config", config: &CapaRuntimeConfig{SidecarManagement: &SidecarConfig{}}},
		{name: "missing sidecar config", config: &CapaRuntimeConfig{AppManagement: &AppConfig{AppId: "app"}}},
		{
			name: "missing app id",
			config: &CapaRuntimeConfig{
				AppManagement:     &AppConfig{},
				SidecarManagement: &SidecarConfig{APIListenAddresses: []string{"127.0.0.1"}, RuntimePort: 3500},
			},
		},
		{
			name: "missing listen address",
			config: &CapaRuntimeConfig{
				AppManagement:     &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{RuntimePort: 3500},
			},
		},
		{
			name: "empty listen address",
			config: &CapaRuntimeConfig{
				AppManagement:     &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{APIListenAddresses: []string{" "}, RuntimePort: 3500},
			},
		},
		{
			name: "invalid port",
			config: &CapaRuntimeConfig{
				AppManagement:     &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{APIListenAddresses: []string{"127.0.0.1"}, RuntimePort: 70000},
			},
		},
		{
			name: "invalid callback port",
			config: &CapaRuntimeConfig{
				AppManagement: &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{
					APIListenAddresses:  []string{"127.0.0.1"},
					RuntimePort:         3500,
					RuntimeCallbackPort: 70000,
				},
			},
		},
		{
			name: "negative callback port",
			config: &CapaRuntimeConfig{
				AppManagement: &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{
					APIListenAddresses:  []string{"127.0.0.1"},
					RuntimePort:         3500,
					RuntimeCallbackPort: -1,
				},
			},
		},
		{
			name: "negative shutdown duration",
			config: &CapaRuntimeConfig{
				AppManagement: &AppConfig{AppId: "app"},
				SidecarManagement: &SidecarConfig{
					APIListenAddresses:       []string{"127.0.0.1"},
					RuntimePort:              3500,
					GracefulShutdownDuration: -time.Second,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := NewCapaRuntime(tt.config).Run(); err == nil {
				t.Fatal("Run() error = nil, want validation error")
			}
		})
	}
}

func validRuntimeConfig(t *testing.T) *CapaRuntimeConfig {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release available port: %v", err)
	}

	return &CapaRuntimeConfig{
		AppManagement: &AppConfig{AppId: "test-app", Env: "test", Cloud: "local"},
		SidecarManagement: &SidecarConfig{
			APIListenAddresses:       []string{"127.0.0.1"},
			RuntimePort:              port,
			GracefulShutdownDuration: time.Second,
		},
	}
}
