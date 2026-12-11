# ---------- Stage 1: build a static Go binary ----------
FROM golang:1.22-alpine AS build
WORKDIR /src

# Copy module files first so the dependency layer is cached between builds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO disabled => fully static binary that runs on distroless/scratch.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------- Stage 2: tiny runtime image ----------
# distroless/static includes CA certificates (required for TLS to MongoDB Atlas)
# and runs as a non-root user. No shell, no package manager => small attack surface.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=5 CMD ["/server", "-healthcheck"]
ENTRYPOINT ["/server"]
