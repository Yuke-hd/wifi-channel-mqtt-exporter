FROM golang:1.26-alpine3.23 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY main.go main_test.go ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go test ./... \
    && CGO_ENABLED=0 go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/wifi-channel-mqtt-exporter \
        .

FROM alpine:3.23

RUN apk add --no-cache iw \
    && test -x /usr/sbin/iw

COPY --from=builder /out/wifi-channel-mqtt-exporter /usr/local/bin/wifi-channel-mqtt-exporter

ENTRYPOINT ["/usr/local/bin/wifi-channel-mqtt-exporter"]
