FROM golang:1.27-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION
RUN CGO_ENABLED=0 go build -ldflags "-X github.com/tx3stn/vrsn/cmd.Version=${VERSION}" -o vrsn

FROM ghcr.io/charmbracelet/vhs:v2.0.0

RUN rm -rf /var/lib/apt/lists/* && \
	apt-get update --allow-releaseinfo-change && \
	apt-get -y install --no-install-recommends git && \
	git config --global --add safe.directory /vhs

COPY --from=builder /app/vrsn /usr/bin/vrsn

ENTRYPOINT ["/usr/bin/vhs"]
