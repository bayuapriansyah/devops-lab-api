# Stage 1: Builder

FROM --platform=$BUILDPLATFORM golang:1.25.1-alpine AS builder

WORKDIR /src

# Target architecture for cross-platform builds
ARG TARGETOS
ARG TARGETARCH

# Copy module
COPY go.mod ./

RUN go mod download

#Copy application source code

COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Compile Go app

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/api ./cmd/api

# Stage 2 : Productionn runtime

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

# Copy binary from builder stage

COPY --from=builder --chown=65532:65532 /out/api /app/api

# Run as non-root user
USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/api"]