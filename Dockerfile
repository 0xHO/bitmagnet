FROM docker.1ms.run/library/golang:1.23.6-alpine3.20 AS build

# The upstream Alpine CDN (dl-cdn.alpinelinux.org) is unreachable from mainland
# China, so point apk at a domestic mirror before installing anything.
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/' /etc/apk/repositories \
    && apk --update add \
    gcc \
    musl-dev \
    git

RUN mkdir /build

COPY . /build

WORKDIR /build

ENV GOPROXY=https://goproxy.cn,direct

RUN go build -ldflags "-s -w -X github.com/bitmagnet-io/bitmagnet/internal/version.GitTag=$(git describe --tags --always --dirty)"

FROM docker.1ms.run/library/alpine:3.20

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/' /etc/apk/repositories \
    && apk --update add \
    curl \
    ca-certificates \
    tzdata \
    iproute2-ss \
    && rm -rf /var/cache/apk/*

COPY --from=build /build/bitmagnet /usr/bin/bitmagnet

ENTRYPOINT ["bitmagnet"]
