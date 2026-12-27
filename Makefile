# Requirements: git, go, vgo
PACKAGE  := github.com/sue445/plant_erd
NAME     := plant_erd
VERSION  := $(shell cat VERSION)
REVISION := $(shell git rev-parse --short HEAD)

SRCS    := $(shell find . -type f -name "*.go")
LDFLAGS := "-s -w -X \"main.Version=$(VERSION)\" -X \"main.Revision=$(REVISION)\""

.DEFAULT_GOAL := bin/$(NAME)

bin/plant_erd: export CGO_ENABLED = 0

bin/plant_erd: $(SRCS)
	go build -ldflags=$(LDFLAGS) -o $@ ./cmd/plant_erd

.PHONY: build
build: bin/plant_erd

.PHONY: gox-plant_erd
gox-plant_erd:
	gox -osarch="$${GOX_OSARCH}" -ldflags=$(LDFLAGS) -output="bin/$(NAME)_{{.OS}}_{{.Arch}}" $(PACKAGE)/cmd/plant_erd

.PHONY: zip
zip:
	cd bin ; \
	for file in *; do \
		zip $${file}.zip $${file} ; \
	done

.PHONY: gox_with_zip
gox_with_zip: clean gox-plant_erd zip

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
integration_test: build
	go test -v _integration/check_readme_test.go

.PHONY: test_all
test_all: test testrace fmt integration_test
