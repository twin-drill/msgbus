# Stage 1: Build msgbus
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN go build -o /usr/local/bin/msgbus .

# Stage 2: Test runtime
FROM alpine:latest
RUN apk add --no-cache bash
COPY --from=builder /usr/local/bin/msgbus /usr/local/bin/msgbus
COPY test/docker/producer.sh /scripts/producer.sh
COPY test/docker/consumer.sh /scripts/consumer.sh
COPY test/docker/stress.sh /scripts/stress.sh
COPY test/docker/wait-sender.sh /scripts/wait-sender.sh
COPY test/docker/wait-receiver.sh /scripts/wait-receiver.sh
RUN chmod +x /scripts/*.sh
