# The server and console of this repository in one image. From the repository root:
#   docker build -f tiny/Dockerfile .
FROM --platform=$BUILDPLATFORM node:20.20.1-alpine AS web
WORKDIR /web
COPY web/package.json web/yarn.lock ./
RUN CYPRESS_INSTALL_BINARY=0 yarn install --frozen-lockfile --network-timeout 1000000
COPY web .
RUN yarn build

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH VERSION=dev COMMIT=unknown
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /server \
    -ldflags="-w -s -X github.com/casdoor/casdoor/util.Version=$VERSION -X github.com/casdoor/casdoor/util.CommitId=$COMMIT" .

FROM alpine:3.22
# /data holds SQLite, /files the uploads of a Local File System provider; volumes mounted there start writable
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 1000 casdoor \
    && install -d -o casdoor -g casdoor /data /files /logs
COPY LICENSE /LICENSE
COPY tiny/app.conf /conf/app.conf
COPY --from=server /server /server
COPY --from=web /web/build /web/build
USER 1000
WORKDIR /
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=5s --start-period=60s \
    CMD wget -qO /dev/null http://127.0.0.1:8000/api/health
ENTRYPOINT ["/server"]
