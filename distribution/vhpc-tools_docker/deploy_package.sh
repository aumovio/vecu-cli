#!/bin/bash

set -eux

source config.sh

GIT_TAG=$(git describe --tags --abbrev=0 --exact-match || true 2>/dev/null)
echo $GIT_TAG
if [ -z "${GIT_TAG}" ]; then
  echo "Refusing to publish unreleased version"
  echo "Ensure that you are running build_docker.sh on a tagged commit"
  exit 1
fi
VERSION=${GIT_TAG#"v"}

docker push $ART_INT/$CONTAINER_NAME:$VERSION
