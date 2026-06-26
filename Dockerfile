FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /agent .

FROM alpine:3.21
RUN apk add --no-cache nftables
COPY --from=builder /agent /app/agent
RUN chmod +x /app/agent
ENTRYPOINT ["/app/agent"]
