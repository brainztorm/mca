FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 -s /sbin/nologin mca && \
    mkdir -p /app && chown mca:mca /app
COPY mca-sonar-gate /usr/local/bin/mca-sonar-gate
RUN chmod 0755 /usr/local/bin/mca-sonar-gate
WORKDIR /app
USER 10001
ENV HOME=/tmp
ENTRYPOINT ["/usr/local/bin/mca-sonar-gate"]
