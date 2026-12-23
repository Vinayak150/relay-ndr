FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /relay ./cmd/relay
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=build /relay /usr/local/bin/relay
USER 65532:65532
ENV RELAY_LISTEN=:8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/relay"]
