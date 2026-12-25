# 1. The web app
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
# Shown in the bar (ADR 0024): .git is not sent to the build, so scripts/version.sh runs outside.
ARG APP_VERSION=dev
RUN VITE_APP_VERSION="${APP_VERSION}" npm run build

# 2. The binary, with the web app inside
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /placard .

# 3. The image: the binary and pdftotext (poppler-utils)
FROM alpine:3.23
ARG UID=1000
RUN apk add --no-cache ca-certificates poppler-utils \
  && adduser -D -u "${UID}" app \
  && mkdir /data && chown app /data
COPY --from=build /placard /usr/local/bin/placard
USER app
VOLUME /data
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8090/api/health || exit 1
ENTRYPOINT ["placard", "--dir", "/data"]
CMD ["serve", "--http", "0.0.0.0:8090"]
