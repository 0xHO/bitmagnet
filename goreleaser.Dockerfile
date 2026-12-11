FROM alpine:latest

LABEL org.opencontainers.image.source = "https://github.com/0xHO/dht-crawler"
RUN ["apk", "--no-cache", "add", "ca-certificates","curl","iproute2-ss"]

COPY dhtcrawler /usr/local/bin/dhtcrawler
ENTRYPOINT ["/usr/local/bin/dhtcrawler"]
