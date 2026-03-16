<h1 align="center">Capa Runtime</h1>

<p align="center">
  <strong>Cloud Application API · Multi-Runtime Sidecar · Write Once, Run Anywhere</strong>
</p>

<p align="center">
  <a href="https://github.com/capa-cloud/capa-java">Capa Java</a> ·
  <a href="https://github.com/capa-cloud/capa-python">Capa Python</a> ·
  <a href="https://github.com/capa-cloud/capa-go">Capa Go</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.18+-00ADD8?logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License">
</p>

---

## 📖 Introduction

**Capa Runtime** is the sidecar implementation of the Capa (Cloud Application API) ecosystem. It provides extended capabilities that complement the Capa SDK, enabling advanced features like traffic interception, Actor model, and external system bindings.

Capa Runtime works alongside [Capa SDK](https://github.com/capa-cloud/capa-java) implementations to provide a complete Multi-Runtime solution for cloud-native applications.

### Dual-Mode Architecture

| Mode | Description | Use Case |
|------|-------------|----------|
| **SDK Mode** | Direct API calls via Capa SDK | Standard operations, low latency |
| **Sidecar Mode** | Capa Runtime provides extended APIs | Actor, Binding, Traffic interception |

---

## 🏗️ Architecture

<p align="center">
  <img src="./docs/architecture.png" alt="Capa Runtime Architecture" width="800">
</p>

### Architecture Layers

```
capa/
├── cmd/                    # Entry points and CLI commands
├── pkg/                    # Core packages
│   ├── actor/             # Actor runtime implementation
│   ├── binding/           # External system bindings
│   ├── proxy/             # Traffic proxy and interception
│   ├── runtime/           # Core runtime logic
│   └── saas/              # SaaS integrations
├── docker/                 # Docker configurations
├── spec/                   # API specifications
└── utils/                  # Utility functions
```

**Key Design Principles:**
- **Optional Sidecar**: Capa Runtime is optional; SDK works independently
- **Extended Capabilities**: Provides APIs that SDK cannot support
- **Dual Mode**: Supports both sidecar and proxyless modes
- **Negotiation**: Application negotiates with proxy to determine mode

---

## ✨ Features

<p align="center">
  <img src="./docs/features.png" alt="Capa Runtime Features" width="750">
</p>

### HTTP Traffic Interception (Experimental)

| Feature | Description | Status |
|---------|-------------|--------|
| iptables Integration | L7 HTTP traffic interception | 🔬 Experimental |
| Traffic Analysis | Monitor and analyze request flow | 🔬 Experimental |
| Request Routing | Dynamic traffic routing | 🔬 Experimental |

> ⚠️ **Warning**: This feature affects the main traffic path. Use with caution in production.

### Actor API

| Feature | Description | Status |
|---------|-------------|--------|
| Virtual Actors | Dapr-style virtual actor model | ✅ Stable |
| State Management | Actor state persistence | ✅ Stable |
| Reminders | Scheduled actor callbacks | ✅ Stable |
| Concurrency | Turn-based concurrency | ✅ Stable |

> Actor model is not suitable for SDK integration and is provided via runtime.

### Binding API

| Feature | Description | Status |
|---------|-------------|--------|
| Input Bindings | Trigger from external sources | ✅ Stable |
| Output Bindings | Send to external systems | ✅ Stable |
| Extensibility | Pluggable binding components | ✅ Stable |

> Binding provides loosely-coupled interaction with external systems.

### SaaS API (Experimental)

| Feature | Description | Status |
|---------|-------------|--------|
| SaaS Connectors | Pre-built SaaS integrations | 🔬 Experimental |
| Data Sync | Bi-directional data synchronization | 🔬 Experimental |
| Webhook Support | Event-driven SaaS interactions | 🔬 Experimental |

---

## 🎯 Motivation

### Why Sidecar?

While Capa SDK provides rich functionality, some capabilities require sidecar architecture:

1. **Actor Model**: Requires persistent connections and scheduling
2. **Traffic Interception**: Needs network-level control (iptables)
3. **Binding**: Benefits from decoupled event processing

### Sidecar or SDK?

| Capability | SDK | Sidecar | Notes |
|------------|-----|---------|-------|
| RPC | ✅ | ✅ | SDK preferred for performance |
| Configuration | ✅ | ✅ | SDK preferred |
| Pub/Sub | ✅ | ✅ | SDK preferred |
| Actor | ❌ | ✅ | Only sidecar |
| Binding | ✅ | ✅ | Sidecar for async |
| Traffic Interception | ❌ | ✅ | Only sidecar |

---

## 🚀 Getting Started

### Prerequisites

- Go 1.18 or higher
- Docker (optional, for containerized deployment)
- Kubernetes (optional, for orchestrated deployment)

### Installation

```bash
# Clone the repository
git clone https://github.com/capa-cloud/capa.git
cd capa

# Build the runtime
go build -o capa-runtime ./cmd

# Run locally
./capa-runtime --config ./config.yaml
```

### Docker Deployment

```bash
# Build Docker image
docker build -t capa-runtime:latest .

# Run container
docker run -d \
  --name capa-runtime \
  -p 3500:3500 \
  -v $(pwd)/config:/config \
  capa-runtime:latest
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: capa-runtime
spec:
  replicas: 1
  selector:
    matchLabels:
      app: capa-runtime
  template:
    metadata:
      labels:
        app: capa-runtime
    spec:
      containers:
      - name: capa-runtime
        image: capa-runtime:latest
        ports:
        - containerPort: 3500
---
apiVersion: v1
kind: Service
metadata:
  name: capa-runtime
spec:
  selector:
    app: capa-runtime
  ports:
  - port: 3500
    targetPort: 3500
```

---

## ⚙️ Configuration

### Control Plane

Capa Runtime minimizes external dependencies. Instead of a dedicated control plane, it uses:

- **Configuration Component**: For dynamic configuration delivery
- **Service Discovery**: Built-in or via external registry

### Operating Modes

#### Sidecar Mode

```yaml
mode: sidecar
sidecar:
  port: 3500
  grpcPort: 50001
  metricsPort: 9090
  traffic:
    interception:
      enabled: true
      port: 80
```

#### Proxyless Mode

```yaml
mode: proxyless
proxyless:
  directConnection: true
  sdkEndpoints:
    - localhost:3500
```

### Negotiation

The application negotiates with the proxy to determine the operating mode:

```go
// Application requests mode preference
mode := runtime.NegotiateMode(
    runtime.WithPreference(runtime.SDKMode),
    runtime.WithFallback(runtime.SidecarMode),
)
```

---

## 📚 API Examples

### Actor API

```go
// Initialize actor runtime
actorRuntime := runtime.NewActorRuntime()

// Register actor type
actorRuntime.RegisterActor("MyActor", &MyActor{})

// Invoke actor method
response, err := actorRuntime.Invoke(
    ctx,
    "MyActor",
    "actor-id-123",
    "DoWork",
    []byte("payload"),
)
```

### Binding API

```go
// Initialize binding
binding := runtime.NewBinding("kafka-binding")

// Send to external system
err := binding.Send(ctx, &runtime.InvokeRequest{
    Data: []byte("message"),
    Metadata: map[string]string{
        "topic": "orders",
    },
})

// Receive from external system
binding.Receive(func(req *runtime.InvokeRequest) (*runtime.InvokeResponse, error) {
    // Process incoming message
    return &runtime.InvokeResponse{Data: []byte("ack")}, nil
})
```

---

## 🌐 Ecosystem

Capa Runtime is part of the Capa Cloud ecosystem:

| Project | Language | Description |
|---------|----------|-------------|
| [capa-java](https://github.com/capa-cloud/capa-java) | Java | Java SDK implementation |
| [capa-python](https://github.com/capa-cloud/capa-python) | Python | Python SDK implementation |
| [capa-go](https://github.com/capa-cloud/capa-go) | Go | Go SDK implementation |
| [cloud-runtimes-jvm](https://github.com/capa-cloud/cloud-runtimes-jvm) | Java | JVM API specification |
| [cloud-runtimes-golang](https://github.com/capa-cloud/cloud-runtimes-golang) | Go | Go API specification |

---

## 🤝 Contributing

We welcome contributions to Capa Runtime!

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Setup

```bash
# Clone and build
git clone https://github.com/capa-cloud/capa.git
cd capa

# Download dependencies
go mod download

# Run tests
go test ./...

# Build binary
go build -o capa-runtime ./cmd
```

---

## 📜 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <strong>Building the future of cloud-native applications with Multi-Runtime architecture</strong>
</p>

<p align="center">
  <a href="https://github.com/capa-cloud">Capa Cloud</a> ·
  <a href="https://capa-cloud.github.io/capa.io/">Documentation</a>
</p>
