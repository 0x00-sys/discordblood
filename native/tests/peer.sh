#!/bin/sh
set -eu
root=$(pwd)
work=$(mktemp -d)
cd "$work"
mkdir dave mls
curl -fsSL https://codeload.github.com/discord/libdave/tar.gz/b5463c443df74db75a713c775b09a847621e6d62 -o dave.tar.gz
curl -fsSL https://codeload.github.com/cisco/mlspp/tar.gz/1cc50a124a3bc4e143a787ec934280dc70c1034d -o mls.tar.gz
echo '7e1e3950e3b87bec716db21a7ded4521674988b97319e8a192045127e4d601a3  dave.tar.gz' | sha256sum -c -
echo '7a9d6318627e548903bc65c3dc5a4de4a90290983efea9a49af8561ed3f999f5  mls.tar.gz' | sha256sum -c -
tar -xzf dave.tar.gz -C dave --strip-components=1
tar -xzf mls.tar.gz -C mls --strip-components=1
sed 's/@MLS_CXX_NAMESPACE@/mlspp/g' mls/cmake/namespace.h.in > mls/include/namespace.h
clang++ -std=c++20 -Imls/include -Imls/lib/bytes/include -Imls/lib/tls_syntax/include -Imls/lib/hpke/include \
    -Idave/cpp/src -Idave/cpp/test/capi -fPIC -shared dave/cpp/test/external_sender.cpp \
    dave/cpp/test/capi/external_sender_wrapper.cpp -L/usr/local/lib -ldave -Wl,-z,defs -o peer.so
clang -std=c11 -Wall -Wextra -Werror -Idave/cpp/test/capi "$root/tests/peer.c" ./peer.so -L/usr/local/lib -ldave -o peer
./peer
