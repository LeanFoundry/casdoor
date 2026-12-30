# The pqlite server that keeps Door's database, https://leanfoundry.github.io/pqlite/. From the repository root:
#   docker build -t door-pqlite tiny/pqlite
FROM --platform=$BUILDPLATFORM alpine:3.22 AS pqlite
ARG TARGETARCH PQLITE_VERSION=v0.1.2
RUN case $TARGETARCH in \
      amd64) sum=0b1a442065042bb1f4ce6ce3baacb98eca5fd8664aef037bd49313402c1b543a;; \
      arm64) sum=d0ea6e155e131ce0794b5cd67657107394df312b6e153f6343560bd47c1b1ad2;; \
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
