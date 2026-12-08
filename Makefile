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
	docker build --build-arg LOGSEQ_REF="$$(cat images/web/UPSTREAM_LOGSEQ_DB_REF)" -f images/web-authentik/Dockerfile -t logseq-selfhost-web-authentik:dev .

manifests:
	kubectl kustomize deploy/kubernetes/base >/dev/null

language:
	cd gateway && go test -count=1 ./tests/integration -run TestGatewayIntegration/TestRepositoryLanguageIsEnglish
