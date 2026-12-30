# The pqlite server that keeps Door's database, https://leanfoundry.github.io/pqlite/. From the repository root:
#   docker build -t door-pqlite tiny/pqlite
FROM --platform=$BUILDPLATFORM alpine:3.22 AS pqlite
ARG TARGETARCH PQLITE_VERSION=v0.1.1
RUN case $TARGETARCH in \
      amd64) sum=7b578364db9d877fbcaefea1a8517009bee9c437b643d735db36697095839155;; \
      arm64) sum=5ff034bfb245fd6bc3ddd7ae559078af469659e05ed89cb7c0fc489142571edc;; \
    esac \
    && wget -qO /pqlite.tar.gz "https://github.com/LeanFoundry/pqlite/releases/download/$PQLITE_VERSION/pqlite_${PQLITE_VERSION}_linux_$TARGETARCH.tar.gz" \
    && echo "$sum  /pqlite.tar.gz" | sha256sum -c - \
    && mkdir -p /out/bin /out/share/pqlite && tar -xzf /pqlite.tar.gz -C /out/share/pqlite --strip-components=1 \
    && mv /out/share/pqlite/pqlite /out/bin/

FROM alpine:3.22
# The user and /data are those of the Door image: both containers share the volume
RUN apk upgrade --no-cache && adduser -D -u 1000 door && install -d -o door -g door /data
COPY --from=pqlite /out/ /usr/local/
COPY pqlite-start /usr/local/bin/pqlite-start
ENV PQLITE_DATA=/data/pqlite
USER 1000
EXPOSE 5432
ENTRYPOINT ["pqlite-start"]
