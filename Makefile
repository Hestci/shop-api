TAG ?= shop-api:v1
BINARY ?= bin/shop-api
IMAGE_TAR ?= dist/$(subst :, _,$(TAG)).tar

.PHONY: build test run docker-build docker-save docker-load clean

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -o $(BINARY) ./cmd/server

test:
	go test ./...

run: build
	PORT=8080 APP_VERSION=v1 HOSTNAME=local $(BINARY)

docker-build:
	docker build -t $(TAG) .

docker-save: docker-build
	mkdir -p dist
	docker save $(TAG) -o $(IMAGE_TAR)
	@echo "Saved $(IMAGE_TAR)"

# Load on remote node: scp dist/shop-api_v1.tar node:/tmp/ && ssh node docker load -i /tmp/shop-api_v1.tar
docker-load:
	docker load -i $(IMAGE_TAR)

clean:
	rm -rf bin dist
