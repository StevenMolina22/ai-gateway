.PHONY: build run test test-race lint clean docker-build docker-run

BINARY := gateway
CMD := ./cmd/gateway

build:
	go build -o bin/$(BINARY) $(CMD)

run: build
	./bin/$(BINARY)

test:
	go test ./... -count=1 -timeout=120s

test-race:
	go test ./... -race -count=1 -timeout=120s

test-v:
	go test ./... -v -count=1 -timeout=120s

clean:
	rm -rf bin/

docker-build:
	docker build -t gopher-gateway .

docker-run:
	docker run --rm --env-file .env -p 8080:8080 gopher-gateway

smoke:
	./scripts/smoke.sh
