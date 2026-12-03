FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache git ca-certificates helm
COPY mca-ci-step /usr/local/bin/mca-ci-step
RUN chmod 0755 /usr/local/bin/mca-ci-step
ENTRYPOINT ["/usr/local/bin/mca-ci-step"]
