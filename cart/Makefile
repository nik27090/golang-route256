BINDIR=${CURDIR}/bin
PACKAGE=route256/cart

.PHONY: bindir
bindir:
	mkdir -p ${BINDIR}

.PHONY: build
build: bindir
	@echo "build cart"
	docker-compose up -d --build

PKGS_UNDER_TEST := ./internal/app/server ./internal/domain/cart/repository ./internal/domain/cart/service
COVERPKG := ./internal/app/server,./internal/domain/cart/repository,./internal/domain/cart/service

.PHONY: test
test:
	@echo "go test (unit)"
	go test -race -count=1 $(PKGS_UNDER_TEST)

.PHONY: cover
cover:
	@echo ">> go test with coverage (unit)"
	go test -race -count=1 \
	  -coverpkg=$(COVERPKG) \
	  -coverprofile=coverage.out \
	  $(PKGS_UNDER_TEST)
	@echo "coverage summary:"
	@go tool cover -func=coverage.out | tail -n1

.PHONY: bench
bench:
	@echo "Running benchmarks"
	go test ./internal/domain/cart/repository -bench=. -benchmem -benchtime=3s

.PHONY: down
down:
	@echo "Stopping containers..."
	docker-compose down

.PHONY: e2e
e2e: build
	@echo "Running e2e tests..."
	go test -tags=e2e ./e2e/tests -count=1 -v
	@$(MAKE) down