#!/usr/bin/env bash
# Build, push and roll out Galaxy Taxi to https://space.oglimmer.com/ (Helm chart: helm/galaxy-taxi).
#   ./oglimmer.sh build   build the arm64 image, push it, restart the deployment
#   ./oglimmer.sh helm    helm upgrade --install the chart (first install and after chart changes)
set -euo pipefail
cd "$(dirname "$0")"

IMAGE="registry.oglimmer.com/galaxy-taxi"
RELEASE="galaxy-taxi"
NAMESPACE="${NAMESPACE:-default}"
# Own docker-container builder, not Kiri's kiri-build: its docker.io mirror can give amd64 base
# images, and the cluster is all arm64 Raspberry Pis.
BUILDER="galaxy-taxi-builder"

ctx() { kubectl config current-context; }

case "${1:-}" in
  build)
    docker buildx inspect "$BUILDER" >/dev/null 2>&1 || docker buildx create --name "$BUILDER" --driver docker-container
    docker buildx build --pull --builder "$BUILDER" --platform linux/arm64 \
      -t "$IMAGE:latest" -t "$IMAGE:$(git rev-parse --short HEAD)" --push .
    if kubectl get deployment "$RELEASE" -n "$NAMESPACE" >/dev/null 2>&1; then
      echo "Restarting $RELEASE in $(ctx)/$NAMESPACE"
      kubectl rollout restart "deployment/$RELEASE" -n "$NAMESPACE"
      kubectl rollout status "deployment/$RELEASE" -n "$NAMESPACE" --timeout=300s
    else
      echo "No deployment yet: run ./oglimmer.sh helm"
    fi
    ;;
  helm)
    echo "helm upgrade --install $RELEASE in $(ctx)/$NAMESPACE"
    helm upgrade --install "$RELEASE" helm/galaxy-taxi -n "$NAMESPACE" --wait --timeout 5m
    echo "Done: https://space.oglimmer.com/"
    ;;
  *) sed -n '2,4p' "$0"; exit 1 ;;
esac
