# syntax=docker/dockerfile:1
FROM docker.io/library/node:26.15.1-alpine AS web
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# Go fetches a newer toolchain when go.mod's go line asks for one.
FROM docker.io/library/golang:1.27.5-alpine AS build
ARG VERSION=dev
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY frontend/embed.go frontend/
COPY --from=web /src/dist/ frontend/dist/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X 'main.version=${VERSION}'" -o /talk ./cmd/talk

FROM scratch
COPY --from=build /talk /talk
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY LICENSE NOTICE /
USER 1000:1000
EXPOSE 8788
HEALTHCHECK --interval=15s --timeout=4s CMD ["/talk", "--config", "/etc/talk/talk.yaml", "healthcheck"]
ENTRYPOINT ["/talk", "--config", "/etc/talk/talk.yaml"]
