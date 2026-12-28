# Blood toolchain only. The project is mounted at /work.
FROM ubuntu:24.04
RUN apt-get -qq update && apt-get -qq install -y clang lld curl ca-certificates git >/dev/null
ARG BLOOD=0.0.25
RUN cd /tmp && f=blood-$BLOOD-linux-x86_64.tar.gz && u=https://github.com/anomalyco/blood/releases/download/v$BLOOD \
 && curl -fsSLO $u/$f && curl -fsSLO $u/SHA256SUMS.txt \
 && grep "  $f\$" SHA256SUMS.txt | sha256sum -c - \
 && mkdir -p /opt/blood && tar -xzf $f -C /opt/blood && rm $f
ENV PATH=/opt/blood:$PATH NO_COLOR=1
WORKDIR /work
