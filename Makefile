.PHONY: test test-sync test-browser lint generate web manifests language

test:
	cd gateway && go test -race ./...

test-sync:
	cd gateway && go test -tags=sync_integration ./tests/integration -run TestGatewayIntegration/TestStandardSyncAdapter -v

test-browser:
	cd gateway && go test -count=1 -tags=browser_integration ./tests/integration -run TestLogseqBrowser -v -timeout=7m

lint:
	cd gateway && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run --build-tags=sync_integration,browser_integration ./...

generate:
	cd gateway && go generate ./internal/handler/rest/web/gen

web:
	cd web && npm ci && npm run build

manifests:
	kubectl kustomize deploy/kubernetes/base >/dev/null
	kubectl kustomize deploy/kubernetes/portal >/dev/null

language:
	@if rg --line-number '\p{Cyrillic}' --glob '!**/node_modules/**' --glob '!**/dist/**' .; then exit 1; else test $$? -eq 1; fi
