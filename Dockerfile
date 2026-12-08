FROM golang:1.23-alpine AS build
WORKDIR /src
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /sentry ./cmd/sentry
FROM alpine:3.21
RUN adduser -D -u 10001 sentry && mkdir /data /web && chown sentry:sentry /data
COPY --from=build /sentry /usr/local/bin/sentry
COPY apps/web/ /web/
USER sentry
ENV SENTRY_CONTAINER_LAB=1
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sentry","-addr","0.0.0.0:8080","-web","/web","-data","/data"]
