# Regenerating the Go runtime protocol

The generated Go files are committed under `pkg/proto/runtime/v1/`. Regenerate them only when a `.proto` file changes, using the same tool versions as the currently tracked output.

## Tool versions

- `protoc` `3.17.3`
- `protoc-gen-go` `1.27.1`
- `protoc-gen-go-grpc` `1.1.0`

Install the Go plugins:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.27.1
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.1.0
```

Confirm that `$(go env GOPATH)/bin` is on `PATH`, then verify the compiler:

```bash
protoc --version
# libprotoc 3.17.3
```

## Generate

Run from the repository root:

```bash
repo_root=$(git rev-parse --show-toplevel)
cd "$repo_root/spec/proto/runtime/v1"
protoc_include=$(CDPATH= cd -- "$(dirname "$(command -v protoc)")/../include" && pwd)

protoc -I . -I "$protoc_include" \
  --go_out="$repo_root/pkg/proto/runtime/v1" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$repo_root/pkg/proto/runtime/v1" \
  --go-grpc_opt=paths=source_relative \
  *.proto

gofmt -w "$repo_root/pkg/proto/runtime/v1"/*.go
```

Do not edit `runtime.pb.go` or `runtime_grpc.pb.go` manually.

## Verify

```bash
go test ./...
git diff --check
git diff -- pkg/proto/runtime/v1
```

Review the generated diff together with the source `.proto` change. A tool-version-only rewrite should not be mixed into an unrelated protocol change.
