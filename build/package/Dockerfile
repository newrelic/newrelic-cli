FROM alpine:3.25.0

# Pull in Alpine security fixes that have reached the package repo but not a
# published alpine image tag yet (e.g. busybox 1.38.0-r13). Needs QEMU for the
# arm64 image, which release-publish.yml sets up before goreleaser runs.
RUN apk upgrade --no-cache

# Add the binary
COPY newrelic /bin/newrelic

ENTRYPOINT ["/bin/newrelic"]
