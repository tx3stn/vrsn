FROM alpine:3.25.0

RUN apk upgrade --no-cache && \
	apk add --no-cache \
	curl=8.24.0-r0 \
	git=2.56.1-r0 \
	musl-dev=1.2.6-r7 && \
	rm -rf /var/cache/apk/*

ENV WORKDIR=/repo
RUN mkdir $WORKDIR && \
	git config --global --add safe.directory $WORKDIR

WORKDIR ${WORKDIR}

ARG TARGETPLATFORM
COPY --chmod=755 $TARGETPLATFORM/vrsn /usr/bin/vrsn

ENTRYPOINT ["vrsn"]
