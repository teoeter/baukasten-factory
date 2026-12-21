# The checks of the monorepo. `make check` runs what CI runs.
#
# Each Go module is checked in its own folder. GOWORK=off keeps a go.work
# that someone made on their machine from changing what the checks see:
# the modules find each other with a replace in each go.mod (ADR-0029).

export GOWORK := off

# The modules of the engine, and the tests of the repository.
ENGINE := fgc core cli
# The web API: a module of its own beside the engine (ADR-0033).
API := api
REPO := evals docs
# Every package that ships Go code is a module of its own.
PACKAGES := $(sort $(patsubst %/go.mod,%,$(wildcard packages/*/go.mod)))
# Each example is a workspace that installs the packages.
EXAMPLES := examples/orders examples/shop

FACTORY := $(CURDIR)/bin/factory

.PHONY: all build build-api check fmt check-engine check-repo check-packages check-examples check-web check-extension \
	$(addprefix check-,$(ENGINE) $(API) $(REPO))

all: check

## build: build the program factory into bin/factory
build:
	cd cli && go build -o $(FACTORY) ./cmd/factory

## build-api: build the program factory-api into bin/factory-api
build-api:
	cd api && go build -o $(CURDIR)/bin/factory-api ./cmd/factory-api

## check: every check of every package
check: fmt check-engine check-api check-repo check-packages check-examples check-web check-extension

## fmt: fail when gofmt would change a Go file
fmt:
	@unformatted="$$(gofmt -l $(ENGINE) $(API) $(REPO) packages)"; \
	test -z "$$unformatted" || { echo "gofmt would change:"; echo "$$unformatted"; exit 1; }

check-engine: $(addprefix check-,$(ENGINE))
check-repo: $(addprefix check-,$(REPO))

## check-fgc, check-core, check-cli, check-api, check-docs: vet and test one module
$(addprefix check-,$(ENGINE) $(API) docs):
	cd $(patsubst check-%,%,$@) && go vet ./... && go test ./...

## check-evals: vet the evals. They run real models, so `go test` skips them
check-evals:
	cd evals && go vet ./... && go vet -tags eval ./...

## check-packages: vet and test every package that ships Go code
check-packages:
	@for module in $(PACKAGES); do \
		echo "== $$module"; \
		(cd $$module && go vet ./... && go test ./...) || exit 1; \
	done

## check-examples: validate each example and run the gates that need no model
check-examples: build
	@# The acceptance tests of orders run the web page of its app with Node.js.
	cd examples/orders/app/web && { [ -d node_modules ] || npm ci; }
	cd examples/orders && apm install && $(FACTORY) validate \
		&& $(FACTORY) gate --loop outer --step specify \
		&& $(FACTORY) gate --loop outer --step plan \
		&& $(FACTORY) gate --loop outer --step build
	cd examples/shop && apm install && $(FACTORY) validate \
		&& $(FACTORY) gate --loop outer --step plan \
		&& $(FACTORY) gate --loop outer --step build

## check-web: typecheck, test and build the web UI, when its dependencies are installed
check-web:
	@if [ -d web/node_modules ]; then cd web && npm run check; \
	else echo "web: skipped, run npm ci in web/ first"; fi

## check-extension: typecheck, test and build the browser extension, when its dependencies are installed
check-extension:
	@if [ -d extension/node_modules ]; then cd extension && npm run check; \
	else echo "extension: skipped, run npm ci in extension/ first"; fi
