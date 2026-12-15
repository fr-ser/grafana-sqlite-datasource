PLUGIN_VERSION ?= $(shell cat package.json | jq .version -r)

UNAME_OS := $(shell uname -s)
UNAME_ARC := $(shell uname -m)

os_suffix := .exe
arc_name := amd64
os_name := windows

ifeq ($(UNAME_OS), Linux)
os_name := linux
os_suffix :=
else ifeq ($(UNAME_OS), Darwin)
os_name := darwin
os_suffix :=
endif

# macOS reports arm64, Linux (e.g. WSL on Windows on ARM or a container on Apple Silicon) aarch64
ifneq ($(filter arm64 aarch64,$(UNAME_ARC)),)
arc_name := arm64
endif

# Grafana versions the end-to-end tests run against:
# the oldest supported version (plugin.json grafanaDependency), the newest release of older majors and the latest release.
# There are no floating major tags (e.g. grafana/grafana:12), so the newest patch release of a major is pinned.
# Override to test a single version, e.g. `make test-e2e-no-build E2E_GRAFANA_VERSIONS=latest`
E2E_GRAFANA_VERSIONS ?= 7.2.0 8.5.27 12.4.17 latest

help:
	@grep -B1 -E "^[a-zA-Z0-9_-]+\:([^\=]|$$)" Makefile \
		| grep -v -- -- \
		| sed 'N;s/\n/###/' \
		| sed -n 's/^#: \(.*\)###\(.*\):.*/\2:###\1/p' \
		| column -t  -s '###'

#: Add git hooks of the project
add-git-hook:
	ln -s ../../githooks/pre-push .git/hooks/pre-push

# pinned for reproducible lint results (see DEVELOPMENT.md#dependency-versions)
GOLANGCI_LINT_VERSION := v2.16.0

#: Install go dependencies (including golangci-lint)
install-go-dependencies: install-go-build-dependencies install-golangci-lint

#: Install the go dependencies to build and test the backend (without golangci-lint)
install-go-build-dependencies:
	go mod download
	@echo Installing tools from tools.go
	@cat tools.go | grep _ | awk -F'"' '{print $$2}' | xargs -tI % go install %

#: Install golangci-lint
install-golangci-lint:
	@# the install script is taken from the release tag (not master), so it cannot change unnoticed
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_LINT_VERSION)/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION)

#: Install Javascript dependencies
install-js-dependencies:
	npm install

#: Install all dependencies
install: install-go-dependencies install-js-dependencies

#: Teardown and start a local Grafana instance
start: teardown
	docker compose up -d grafana
	@echo "Go to http://localhost:3000/"

#: Teardown the docker resources
teardown:
	docker compose down --remove-orphans --volumes --timeout=2

#: Build the backend for the local architecture
build-backend-local:
	go build -o dist/gpx_sqlite-datasource_$(os_name)_$(arc_name)$(os_suffix) ./pkg

#: Build the backend for the docker architecture
build-backend-docker:
	@# CGO is disabled (as in the release build) so the binary is static and runs on every Grafana image (e.g. alpine based ones)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(arc_name) go build -o dist/gpx_sqlite-datasource_linux_$(arc_name) ./pkg

#: Build the backend for all supported environments
build-backend-all:
	mage BuildAllAndMore

#: Build the frontend
build-frontend:
	npm run build

#: Build the frontend and watch for changes
build-frontend-watch:
	npm run dev

#: Package up the build artifacts and zip them in a file
package-and-zip:
	chmod +x ./dist/gpx_*
	cp -R dist dist_old

	npm run sign
	mv dist frser-sqlite-datasource
	zip frser-sqlite-datasource-$(PLUGIN_VERSION).zip ./frser-sqlite-datasource -r
	rm -rf frser-sqlite-datasource
	mv dist_old dist

#: Build the frontend and backend for the local and test environment
build: build-frontend build-backend-local build-backend-docker

#: Run the end-to-end tests with Playwright after building the backend for docker
test-e2e: build-backend-docker build-frontend test-e2e-no-build

#: Run the end-to-end tests with Playwright (all Grafana versions in parallel) without building the backend for docker. This can be helpful if the packages have already been built and signed
test-e2e-no-build:
	./scripts/test-e2e.sh $(E2E_GRAFANA_VERSIONS)

#: Switch the Grafana config of the end-to-end tests to production mode, to test a signed plugin as installed by users (changes grafana_config/grafana.ini)
e2e-production-mode:
	@# -i.bak works with GNU and BSD (macOS) sed
	sed -i.bak -e 's/allow_loading_unsigned_plugins = true//' -e 's/app_mode = development/app_mode = production/' grafana_config/grafana.ini
	rm grafana_config/grafana.ini.bak

#: Run Grafana's plugin validator (the checks of the plugin review, in Docker) on the plugin in dist/ and the source code
validate-plugin:
	./scripts/validate-plugin.sh

#: Print the Grafana versions of the end-to-end tests as a JSON array (used for the CI matrix)
print-e2e-grafana-versions:
	@printf '%s\n' $(E2E_GRAFANA_VERSIONS) | jq -R . | jq -cs .

#: Run the frontend tests
test-frontend:
	npm run test:ci
	npm run lint
	npm run typecheck
	npm run typecheck:min-grafana

#: Run the backend tests
test-backend:
	gotestsum --format testname -- -count=1 -cover ./pkg/plugin...
	@echo
	@echo "Linting Checks:"
	@golangci-lint run ./pkg/... && echo "Linting passed!\n"

#: Run all tests (frontend, backend, end-to-end)
test: 
	# clear the dist directory in case a previous version of the plugin was signed
	rm -rf dist
	make test-backend
	make test-frontend
	make test-e2e
	make teardown
