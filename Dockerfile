# Dost: one Go binary with the React app embedded.

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS app
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dost ./cmd/dost

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=app /dost /dost
ENV DOST_ADDR=0.0.0.0:8095 \
    DOST_DB=/data/dost.db
VOLUME /data
EXPOSE 8095
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8095/api/health || exit 1
ENTRYPOINT ["/dost"]
