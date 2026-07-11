FROM golang:1.26.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/capa ./cmd/capa

FROM scratch

COPY --from=build /out/capa /capa
USER 65532:65532
EXPOSE 3500
ENTRYPOINT ["/capa"]
CMD ["--listen-address=0.0.0.0"]
