.PHONY: test test-integration loadtest docker-build docker-tag mcp-smoke

test:
	go test ./...

test-integration:
	QDRANT_INTEGRATION=1 go test -tags=integration ./...

loadtest:
	k6 run scripts/loadtest_k6.js

docker-build:
	docker build -t reasoningbank:dev .

docker-tag:
	@if [ -z "$$VERSION" ]; then echo "VERSION is required"; exit 1; fi
	docker build --build-arg VERSION=$$VERSION -t reasoningbank:$$VERSION .

mcp-smoke:
	printf '{"jsonrpc":"2.0","id":1,"method":"initialize"}\n' | go run ./cmd/mcp -config config/config.yaml
