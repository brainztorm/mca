FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache git ca-certificates wget && \
    adduser -D -u 10001 -s /sbin/nologin mca && \
    mkdir -p /gobin /app && chown mca:mca /app
COPY mca-controller /usr/local/bin/mca-controller
COPY mca-netpol-gate /usr/local/bin/mca-netpol-gate
COPY mca-sonar-gate /usr/local/bin/mca-sonar-gate
RUN chmod 0755 /usr/local/bin/mca-controller /usr/local/bin/mca-netpol-gate /usr/local/bin/mca-sonar-gate && \
    ln -sf /usr/local/bin/mca-controller /gobin/mca-controller && \
    ln -sf /usr/local/bin/mca-netpol-gate /gobin/mca-netpol-gate && \
    ln -sf /usr/local/bin/mca-sonar-gate /gobin/mca-sonar-gate
WORKDIR /app
USER 10001
ENV HOME=/tmp
ENTRYPOINT ["/usr/local/bin/mca-controller"]
