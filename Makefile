.PHONY: test test-cover test-live e2e e2e-live npm-install

# Unit + mocked integration (no Reddit credentials)
test:
	go test ./...
	npm test

test-cover:
	go test -race -coverprofile=coverage.out ./...

# Live tests against real Reddit using cookie auth only.
# Requires .env.test with SOURCE_REDDIT_COOKIE and DEST_REDDIT_COOKIE,
# and the app running at LIVE_API_URL (default http://127.0.0.1:5005).
test-live:
	node scripts/run-with-env.js go test -tags=integration ./internal/integration/... -v

# Playwright against fake Reddit (cookie flows, no secrets)
e2e:
	npm run e2e

# Playwright against real Reddit (cookie auth; needs SOURCE/DEST_REDDIT_COOKIE)
e2e-live:
	node scripts/run-with-env.js npm run e2e:live

npm-install:
	npm install --registry=https://registry.npmjs.org/
	npx playwright install chromium

build-e2e-server:
	go build -tags e2e -o bin/e2e-server ./cmd/e2e-server
