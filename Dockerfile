# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /build
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /pdf2txt ./cmd/pdf2txt

# Stage 2: Runtime — minimal image with only required tools
FROM alpine:3.21
RUN apk add --no-cache \
      poppler-utils \
      tesseract-ocr \
      tesseract-ocr-data-eng \
    && adduser -D -H pdf2txt

COPY --from=builder /pdf2txt /usr/local/bin/pdf2txt

# Directories for bind mounts
RUN mkdir -p /input /output /tmp/pdf2txt && \
    chown pdf2txt:pdf2txt /output /tmp/pdf2txt

USER pdf2txt
ENTRYPOINT ["/usr/local/bin/pdf2txt"]
CMD ["--source", "/input", "--dest", "/output"]
