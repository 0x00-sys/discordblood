# The Blood bot, built from the root of the repository.
FROM blood-toolchain:0.0.25 AS build
WORKDIR /src
COPY . .
RUN blood pkg fetch && blood build bench.main --release -o /bot/bench
FROM ubuntu:24.04
COPY --from=build /bot/bench /bot/bench
RUN mkdir -p /etc/ssl/certs
CMD ["/bot/bench"]
