#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MSYS_NO_PATHCONV=1
image=blood-toolchain:0.0.25
mkdir -p .blood
dir=$(mktemp -d "$PWD/.blood/fleet.XXXXXXXX")
trap 'rm -rf "$dir"' EXIT
(cd stress/fake && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o "$dir/fleet-test" .)
docker run --rm --platform linux/amd64 -v "$PWD:/work" -v "$dir:/lab" \
    -v discordblood-cache:/root/.cache/blood "$image" \
    sh -ec 'blood build stress.main --release -o /tmp/fleet && cp /tmp/fleet /lab/fleet'
cd "$dir"
umask 077
cat > ca.conf <<'CONF'
[req]
distinguished_name=dn
x509_extensions=v3
prompt=no
[dn]
CN=Local fleet CA
[v3]
basicConstraints=critical,CA:TRUE
keyUsage=critical,keyCertSign,cRLSign
CONF
cat > server.ext <<'CONF'
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=serverAuth
subjectAltName=IP:127.0.0.1
CONF
openssl ecparam -name prime256v1 -genkey -noout -out ca.key
openssl req -new -x509 -key ca.key -sha256 -days 1 -out ca.pem -config ca.conf
openssl ecparam -name prime256v1 -genkey -noout -out server.key
openssl req -new -key server.key -out server.csr -subj '/CN=localhost'
openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -CAcreateserial -out server.pem -sha256 -days 1 -extfile server.ext
docker run --init --rm --network none --platform linux/amd64 --ulimit nofile=65536:65536 \
    -v "$dir:/lab:ro" -w /lab -v "$dir/ca.pem:/etc/ssl/certs/ca-certificates.crt:ro" \
    -e FLEET="${FLEET:-48}" "$image" ./fleet-test -test.v -test.run '^TestFleet$' -test.timeout 100s
