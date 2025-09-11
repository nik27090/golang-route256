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

.PHONY: deps-proto
deps-proto:
	GOBIN=$(BINDIR) go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.1 && \
	GOBIN=$(BINDIR) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0 && \
	GOBIN=$(BINDIR) go install github.com/envoyproxy/protoc-gen-validate@v1.0.4 && \
    GOBIN=$(BINDIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.19.1 && \
	GOBIN=$(BINDIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.19.1 && \
	GOBIN=$(BINDIR) go install github.com/go-swagger/go-swagger/cmd/swagger@v0.30.5

.PHONY: vendor-rm
vendor-rm:
	rm -rf vendor-proto

.PHONY: vendor-proto/google/protobuf
vendor-proto/google/protobuf:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/protocolbuffers/protobuf vendor-proto/protobuf &&\
	cd vendor-proto/protobuf &&\
	git sparse-checkout set --no-cone src/google/protobuf &&\
	git checkout
	mkdir -p vendor-proto/google
	mv vendor-proto/protobuf/src/google/protobuf vendor-proto/google
	rm -rf vendor-proto/protobuf

.PHONY: vendor-proto/validate
vendor-proto/validate:
	git clone -b main --single-branch --depth=2 --filter=tree:0 \
	https://github.com/bufbuild/protoc-gen-validate vendor-proto/tmp && \
	cd vendor-proto/tmp && \
	git sparse-checkout set --no-cone validate &&\
	git checkout
	mkdir -p vendor-proto/validate
	mv vendor-proto/tmp/validate vendor-proto/
	rm -rf vendor-proto/tmp

.PHONY: vendor-proto/google/api
vendor-proto/google/api:
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 \
 		https://github.com/googleapis/googleapis vendor-proto/googleapis && \
 	cd vendor-proto/googleapis && \
	git sparse-checkout set --no-cone google/api && \
	git checkout
	mkdir -p  vendor-proto/google
	mv vendor-proto/googleapis/google/api vendor-proto/google
	rm -rf vendor-proto/googleapis

.PHONY: vendor-proto/protoc-gen-openapiv2/options
vendor-proto/protoc-gen-openapiv2/options:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 \
 		https://github.com/grpc-ecosystem/grpc-gateway vendor-proto/grpc-ecosystem && \
 	cd vendor-proto/grpc-ecosystem && \
	git sparse-checkout set --no-cone protoc-gen-openapiv2/options && \
	git checkout
	mkdir -p vendor-proto/protoc-gen-openapiv2
	mv vendor-proto/grpc-ecosystem/protoc-gen-openapiv2/options vendor-proto/protoc-gen-openapiv2
	rm -rf vendor-proto/grpc-ecosystem

.PHONY: vendor-proto
vendor-proto: vendor-rm vendor-proto/google/protobuf vendor-proto/validate vendor-proto/google/api vendor-proto/protoc-gen-openapiv2/options

LOMS_PROTO_DIR := ../loms/api/loms/v1
LOMS_OUTPUT_DIR := pkg/loms/v1

.PHONY: proto-loms
proto-loms:
	@echo ">> protoc generate (loms)"
	protoc \
		-I $(LOMS_PROTO_DIR) \
		-I vendor-proto \
		--plugin=protoc-gen-go=$(BINDIR)/protoc-gen-go \
		--go_out $(LOMS_OUTPUT_DIR) \
		--go_opt paths=source_relative \
		--plugin=protoc-gen-go-grpc=$(BINDIR)/protoc-gen-go-grpc \
		--go-grpc_out $(LOMS_OUTPUT_DIR) \
		--go-grpc_opt paths=source_relative \
		--plugin=protoc-gen-validate=$(BINDIR)/protoc-gen-validate \
		--validate_out=lang=go,paths=source_relative:$(LOMS_OUTPUT_DIR) \
		--plugin=protoc-gen-grpc-gateway=$(BINDIR)/protoc-gen-grpc-gateway \
		--grpc-gateway_out $(LOMS_OUTPUT_DIR) \
		--grpc-gateway_opt logtostderr=true \
		--grpc-gateway_opt paths=source_relative \
		--grpc-gateway_opt generate_unbound_methods=true \
		--plugin=protoc-gen-openapiv2=$(BINDIR)/protoc-gen-openapiv2 \
		--openapiv2_out $(LOMS_OUTPUT_DIR) \
		--openapiv2_opt logtostderr=true \
		$(LOMS_PROTO_DIR)/loms.proto
	@go mod tidy