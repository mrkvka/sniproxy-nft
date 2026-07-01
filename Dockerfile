FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /agent .

FROM debian:bookworm-slim
COPY --from=builder /agent /app/agent
RUN chmod +x /app/agent
ENTRYPOINT ["/app/agent"]
