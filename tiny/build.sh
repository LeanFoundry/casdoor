#!/bin/sh
# Build the tiny-k8s Casdoor image and load it into KubeSolo.
#   tiny/build.sh            -> image localhost/casdoor:v4.27.1-tiny, loaded into KubeSolo
# KIRI_NODE: the tiny-k8s node launcher (stack/kiri-node/kiri-node there) when the node runs on Kiri; default: kiri-node in PATH
set -eu
cd "$(dirname "$0")/.."
TAG=${TAG:-v4.27.1-tiny}
version=$(git describe --tags --always 2>/dev/null || echo dev)
commit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown)
docker build -f tiny/Dockerfile --build-arg VERSION="$version" --build-arg COMMIT="$commit" -t "localhost/casdoor:${TAG}" .
# The node named kubesolo is either a kiri-node (pods on Kiri's native CRI, has
# /kiri-sock/cri.sock) or the stock KubeSolo container (embedded containerd).
KIRI_NODE=${KIRI_NODE:-kiri-node}
if docker exec kubesolo test -S /kiri-sock/cri.sock 2>/dev/null; then
  "$KIRI_NODE" load "localhost/casdoor:${TAG}"
else
  kubesoloctl load "localhost/casdoor:${TAG}"
fi
echo "built and loaded localhost/casdoor:${TAG}"
