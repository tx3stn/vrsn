BINARY_NAME=vrsn
DIR ?= ./...
PWD ?= $(shell pwd)
VERSION ?= $(shell head -n 1 VERSION)
GOARCH ?= $(shell go env GOARCH)
IMAGE ?= ${BINARY_NAME}:local

define ajv-docker
	docker run --rm -v "${PWD}":/repo weibeld/ajv-cli:5.0.0 ajv --spec draft7
endef

define circleci-docker
	docker run --rm -v ${PWD}/.circleci:/repo circleci/circleci-cli:alpine
endef

define taplo-docker
	docker run --rm -v "${PWD}":/repo -it tamasfe/taplo:0.10.0
endef

.PHONY: build
build:
	@CGO_ENABLED=0 go build -ldflags "-X github.com/tx3stn/vrsn/cmd.Version=${VERSION}" -o ${BINARY_NAME}

.PHONY: build-image
build-image:
	@CGO_ENABLED=0 GOOS=linux GOARCH=${GOARCH} go build -ldflags "-X github.com/tx3stn/vrsn/cmd.Version=${VERSION}" -o linux/${GOARCH}/${BINARY_NAME}
	@docker build --platform linux/${GOARCH} --tag ${IMAGE} .

.PHONY: generate-gifs
generate-gifs:
	@docker build --build-arg VERSION=${VERSION} --tag ${BINARY_NAME}-vhs:demo -f ./.docker/demo-gif.Dockerfile .
	@docker run --rm -v ${PWD}:/vhs ${BINARY_NAME}-vhs:demo /vhs/.scripts/gifs/demo.tape
	@docker run --rm -v ${PWD}:/vhs ${BINARY_NAME}-vhs:demo /vhs/.scripts/gifs/accessible-mode.tape

.PHONY: install
install: build
	@sudo cp ./${BINARY_NAME} /usr/local/bin/${BINARY_NAME}

.PHONY: lint
lint:
	@hadolint Dockerfile
	@golangci-lint fmt ${DIR}
	@golangci-lint run --fix ${DIR}

.PHONY: test
test: testsum test-e2e

.PHONY: testsum
testsum:
	@CGO_ENABLED=1 gotestsum --format-hide-empty-pkg --format pkgname-and-test-fails -- -race -cover ${DIR}

.PHONY: test-e2e
test-e2e:
	@docker build . -f .docker/bats-tests.Dockerfile -t vrsn/e2e-tests:local
	@docker run --rm -it -v ${PWD}/.scripts:/code vrsn/e2e-tests:local bats --verbose-run --formatter pretty /code/e2e-tests

.PHONY: validate-ci
validate-ci:
	@$(circleci-docker) config validate /repo/config.yml

.PHONY: validate-orb
validate-orb:
	@$(circleci-docker) orb validate /repo/orb.yml

.PHONY: validate-example-config
validate-example-config:
	@$(taplo-docker) --verbose --colors always lint /repo/.schema/vrsn.toml

.PHONY: validate-schema
validate-schema:
	@$(ajv-docker) compile -s /repo/.schema/vrsn.json

