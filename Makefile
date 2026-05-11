# ====== CONFIG ======
APP_NAME=ops-system

PROTO_DIR=proto
PROTO_FILES=$(shell find $(PROTO_DIR) -name "*.proto")

GO_OUT=paths=source_relative

# ====== TOOLS ======
PROTOC_GEN_GO=$(shell which protoc-gen-go)
PROTOC_GEN_GO_GRPC=$(shell which protoc-gen-go-grpc)

# ====== COMMANDS ======

.PHONY: proto
proto: proto-auth proto-order proto-notification

# ===== AUTH =====
.PHONY: proto-auth
proto-auth:
	protoc -I=$(PROTO_DIR) \
		--go_out=paths=source_relative:auth-service/internal/pb \
		--go-grpc_out=paths=source_relative:auth-service/internal/pb \
		$(PROTO_DIR)/auth/auth.proto

# ===== ORDER =====
.PHONY: proto-order
proto-order:
	protoc -I=$(PROTO_DIR) \
		--go_out=paths=source_relative:order-service/internal/pb \
		--go-grpc_out=paths=source_relative:order-service/internal/pb \
		$(PROTO_DIR)/order/order.proto

.PHONY: proto-order-auth
proto-order-auth:
	protoc -I=$(PROTO_DIR) \
		--go_out=paths=source_relative:order-service/internal/pb \
		--go-grpc_out=paths=source_relative:order-service/internal/pb \
		$(PROTO_DIR)/auth/auth.proto

# ===== NOTIFICATION =====
.PHONY: proto-notification
proto-notification:
#	protoc -I=$(PROTO_DIR) \
#		--go_out=paths=source_relative:notification-service/internal/pb \
#		--go-grpc_out=paths=source_relative:notification-service/internal/pb \
#		$(PROTO_DIR)/notification/notification.proto

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: build
build:
	go build ./...

.PHONY: run
run:
	docker-compose up --build

.PHONY: down
down:
	docker-compose down

.PHONY: test
test:
	go test ./... -v

.PHONY: lint
lint:
	golangci-lint run

.PHONY: clean
clean:
	find . -name "*.pb.go" -delete
