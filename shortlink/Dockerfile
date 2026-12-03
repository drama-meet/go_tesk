//使Docker知道如何把go程序编译成镜像
FROM golang:1.26.4-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shortlink .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=builder /out/shortlink ./shortlink
COPY config/config_example.yaml ./config/config.yaml
COPY log.html links.html ./
USER app
EXPOSE 8080
ENTRYPOINT ["./shortlink"]
