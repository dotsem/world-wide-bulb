FROM alpine:3.24 AS data

RUN mkdir -p /app/data && chown -R 10001:10001 /app

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=data --chown=10001:10001 /app /app
COPY bin/wwb /app/wwb

WORKDIR /app

# uid 10001 keeps existing wwb-data volumes writable
USER 10001:10001
EXPOSE 8080

ENTRYPOINT ["/app/wwb"]
