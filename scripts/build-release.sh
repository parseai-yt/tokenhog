#!/bin/sh
# Builds the release files into dist/: one archive per platform and checksums.txt.
# Uploading them to a GitHub release is a separate, manual step.
set -eu
cd "$(dirname "$0")/.."
version=${1:?usage: scripts/build-release.sh VERSION}
rm -rf dist && mkdir dist
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
	os=${target%/*} arch=${target#*/}
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$version" -o dist/tokenhog .
	tar -czf "dist/tokenhog_${os}_${arch}.tar.gz" -C dist tokenhog
	rm dist/tokenhog
done
(cd dist && shasum -a 256 *.tar.gz > checksums.txt)
ls -la dist
