# Postgres 17 with PgBouncer in the same container: tini is PID 1, pg-with-bouncer runs the
# official entrypoint (Postgres) and PgBouncer, and stops the container when either ends.
FROM postgres:17-alpine
RUN apk add --no-cache pgbouncer tini \
 && install -d -o postgres -g postgres -m 700 /run/pgbouncer
COPY pgbouncer.ini pgbouncer-hba.conf /etc/pgbouncer/
COPY pg-with-bouncer pgb-sync /usr/local/bin/
STOPSIGNAL SIGINT
ENTRYPOINT ["/sbin/tini", "--", "pg-with-bouncer"]
CMD ["postgres"]
