FROM blood-toolchain:0.0.25
RUN apt-get -qq update && apt-get -qq install -y --no-install-recommends libsodium-dev unzip >/dev/null \
 && curl -fsSL https://github.com/discord/libdave/releases/download/v1.3.0%2Fcpp/libdave-Linux-X64-boringssl.zip -o /tmp/libdave.zip \
 && echo '096e2b4cb64f4c9a5551b954ff717a89db7c5fe94e901860c339dd98d6f2c15d  /tmp/libdave.zip' | sha256sum -c - \
 && unzip -q /tmp/libdave.zip -d /usr/local && ldconfig && rm /tmp/libdave.zip
