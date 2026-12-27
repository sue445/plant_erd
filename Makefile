# Requirements: git, go, vgo
NAME     := plant_erd
VERSION  := $(shell cat VERSION)
REVISION := $(shell git rev-parse --short HEAD)

SRCS    := $(shell find . -type f -name "*.go")
LDFLAGS := "-s -w -X \"main.Version=$(VERSION)\" -X \"main.Revision=$(REVISION)\""

.DEFAULT_GOAL := bin/$(NAME)

bin/plant_erd bin/plant_erd-oracle: export CGO_ENABLED = 0

bin/%: cmd/%/main.go
	go build -ldflags=$(LDFLAGS) -o bin/$(NAME) -o $@ $<

.PHONY: build
build: bin/plant_erd

.PHONY: build-oracle
build-oracle: bin/plant_erd-oracle

.PHONY: clean
clean:
	rm -rf bin/*

.PHONY: tag
tag:
	git tag -a $(VERSION) -m "Release $(VERSION)"
	git push --tags

.PHONY: release
release: tag
	git push origin master

.PHONY: test
test:
	go test -count=1 $${TEST_ARGS} ./...

.PHONY: testrace
testrace:
	go test -count=1 $${TEST_ARGS} -race ./...

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: integration_test
integration_test: build build-oracle
	go test -v _integration/check_readme_test.go

.PHONY: test_all
test_all: test testrace fmt integration_test
