# syntax=docker/dockerfile:1

ARG GO_VERSION=1.26.5
ARG NODE_VERSION=24.16.0

FROM node:${NODE_VERSION}-bookworm-slim AS web-dependencies
WORKDIR /workspace/web
COPY web/package.json web/package-lock.json ./
RUN npm ci

FROM web-dependencies AS web-development
COPY web/ ./
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM web-dependencies AS web-build
COPY web/ ./
RUN npm run build

FROM golang:${GO_VERSION}-bookworm AS go-build
WORKDIR /workspace
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY db/migrations/ ./db/migrations/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/api ./cmd/api \
  && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/worker ./cmd/worker \
  && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/admin ./cmd/admin

FROM debian:bookworm-slim AS runtime
RUN groupadd --system app \
  && useradd --system --gid app --home-dir /app app \
  && mkdir -p /app/web /var/lib/recruitment-automation/files \
  && chown -R app:app /app /var/lib/recruitment-automation
WORKDIR /app
COPY --from=go-build --chown=app:app /out/api /out/worker /out/admin ./
COPY --from=web-build --chown=app:app /workspace/web/dist ./web/dist
USER app
EXPOSE 8080
VOLUME ["/var/lib/recruitment-automation"]
ENTRYPOINT ["/app/api"]
