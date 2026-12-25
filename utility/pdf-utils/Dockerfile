# Runtime image only. The build pipeline (go buildspec) compiles ./app from the
# full repository checkout first - pdf-utils needs ../../core-services via its
# go.mod replace, which a Docker build context rooted here cannot see.
FROM alpine:3.20

# Ghostscript merges and compresses the PDFs.
RUN apk add --no-cache ghostscript ca-certificates

WORKDIR /opt/app
COPY app /opt/app/app

# Numeric non-root user, so Kubernetes runAsNonRoot can verify it.
USER 65532:65532
ENTRYPOINT ["/opt/app/app"]
