FROM golang:1.26-bookworm AS build
WORKDIR /bot
COPY . .
RUN CGO_ENABLED=0 go build -o /bot/bench .
FROM ubuntu:24.04
COPY --from=build /bot/bench /bot/bench
RUN mkdir -p /etc/ssl/certs
CMD ["/bot/bench"]
