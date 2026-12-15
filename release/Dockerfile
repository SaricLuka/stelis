FROM alpine:3.23
ARG TARGETARCH
COPY --chmod=755 linux-${TARGETARCH}/stelis-server /usr/local/bin/stelis-server
USER nobody
ENTRYPOINT ["/usr/local/bin/stelis-server"]
