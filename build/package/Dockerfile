FROM alpine:3.24

# Pull in security fixes (openssl, zlib, ...) published after the base image was built.
RUN apk upgrade --no-cache

# Add the binary
COPY newrelic /bin/newrelic

ENTRYPOINT ["/bin/newrelic"]
