.PHONY: dev test doctor build build-fc build-docker build-linux build-win clean clear deploy deploy-dev deploy-prod remove remove-dev remove-prod run

APP_NAME ?= server
DIST_DIR ?= dist
FC_DIR ?= $(DIST_DIR)/fc
FC_DEPLOY_DIR ?= deploy/fc
DOCKER_DEPLOY_DIR ?= deploy/docker
DOCKER_CODE_DIR ?= $(DOCKER_DEPLOY_DIR)/code
LOG_DIRS ?= logs $(DOCKER_DEPLOY_DIR)/logs
BUILD_FLAGS := -trimpath -ldflags "-s -w"
DEPLOY_ENV ?= prod
SERVERLESS_TEMPLATE ?= s.yaml
SERVERLESS_ENV_FILE ?= $(FC_DEPLOY_DIR)/.env.serverless

-include $(SERVERLESS_ENV_FILE)
-include $(SERVERLESS_ENV_FILE).$(DEPLOY_ENV)

DEPLOY_REGION ?= cn-hongkong
FUNCTION_PREFIX ?= fc-api-go
FC_RUNTIME ?= custom.debian11
S_ACCESS ?= default
FC_GOARCH ?= amd64
LINUX_GOARCH ?= amd64
WIN_GOARCH ?= amd64

dev:
	go run ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

doctor:
	@echo "== toolchain =="
	@command -v go >/dev/null 2>&1 && go version || { echo "missing: go"; exit 1; }
	@command -v s >/dev/null 2>&1 && s --version || { echo "missing: Serverless Devs CLI (s)"; exit 1; }
	@echo
	@echo "== deploy config =="
	@test -f "$(FC_DEPLOY_DIR)/$(SERVERLESS_TEMPLATE)" && echo "ok: $(FC_DEPLOY_DIR)/$(SERVERLESS_TEMPLATE)" || { echo "missing: $(FC_DEPLOY_DIR)/$(SERVERLESS_TEMPLATE)"; exit 1; }
	@test -f "$(SERVERLESS_ENV_FILE)" && echo "ok: $(SERVERLESS_ENV_FILE)" || { echo "missing: $(SERVERLESS_ENV_FILE)"; exit 1; }
	@test -x "$(FC_DEPLOY_DIR)/bootstrap" && echo "ok: $(FC_DEPLOY_DIR)/bootstrap" || { echo "missing or not executable: $(FC_DEPLOY_DIR)/bootstrap"; exit 1; }
	@test -f ".env.$(DEPLOY_ENV)" && echo "ok: .env.$(DEPLOY_ENV)" || echo "warn: .env.$(DEPLOY_ENV) not found; build-fc will skip it"
	@echo
	@echo "== deploy vars =="
	@echo "DEPLOY_ENV=$(DEPLOY_ENV)"
	@echo "DEPLOY_REGION=$(DEPLOY_REGION)"
	@echo "FUNCTION_PREFIX=$(FUNCTION_PREFIX)"
	@echo "FC_RUNTIME=$(FC_RUNTIME)"
	@echo "S_ACCESS=$(S_ACCESS)"
	@echo "FC_GOARCH=$(FC_GOARCH)"
	@echo
	@echo "== dist =="
	@test -d "$(FC_DIR)" && echo "ok: $(FC_DIR)" || echo "warn: $(FC_DIR) not found; run make build-fc before deploy"
	@test -x "$(FC_DIR)/bootstrap" && echo "ok: $(FC_DIR)/bootstrap" || echo "warn: $(FC_DIR)/bootstrap not found or not executable"
	@test -x "$(FC_DIR)/server" && echo "ok: $(FC_DIR)/server" || echo "warn: $(FC_DIR)/server not found or not executable"
	@echo
	@echo "== docker =="
	@test -f "$(DOCKER_DEPLOY_DIR)/Dockerfile" && echo "ok: $(DOCKER_DEPLOY_DIR)/Dockerfile" || echo "warn: $(DOCKER_DEPLOY_DIR)/Dockerfile not found"
	@test -f "$(DOCKER_DEPLOY_DIR)/docker-compose.yaml" && echo "ok: $(DOCKER_DEPLOY_DIR)/docker-compose.yaml" || echo "warn: $(DOCKER_DEPLOY_DIR)/docker-compose.yaml not found"
	@test -x "$(DOCKER_CODE_DIR)/server" && echo "ok: $(DOCKER_CODE_DIR)/server" || echo "warn: $(DOCKER_CODE_DIR)/server not found or not executable; run make build-docker"

clean:
	rm -rf $(DIST_DIR) $(DOCKER_CODE_DIR) $(LOG_DIRS)

clear: clean

build:
	mkdir -p $(DIST_DIR)
	go build $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME) ./cmd/server

build-fc:
	rm -rf $(FC_DIR)
	mkdir -p $(FC_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(FC_GOARCH) go build $(BUILD_FLAGS) -o $(FC_DIR)/server ./cmd/server
	cp $(FC_DEPLOY_DIR)/bootstrap $(FC_DIR)/bootstrap
	chmod +x $(FC_DIR)/bootstrap
	cp .env.$(DEPLOY_ENV) $(FC_DIR)/.env.$(DEPLOY_ENV) || true
	printf "%s\n" "This directory is the Function Compute deployment root." > $(FC_DIR)/README.deploy.txt

build-docker:
	rm -rf $(DOCKER_CODE_DIR)
	mkdir -p $(DOCKER_CODE_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(LINUX_GOARCH) go build $(BUILD_FLAGS) -o $(DOCKER_CODE_DIR)/server ./cmd/server
	cp .env.$(DEPLOY_ENV) $(DOCKER_CODE_DIR)/.env.$(DEPLOY_ENV) || true
	printf "%s\n" "This directory is the Docker deployment code root." > $(DOCKER_CODE_DIR)/README.deploy.txt

build-linux:
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(LINUX_GOARCH) go build $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-$(LINUX_GOARCH) ./cmd/server

build-win:
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=$(WIN_GOARCH) go build $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-$(WIN_GOARCH).exe ./cmd/server

deploy: build-fc
	cd $(FC_DEPLOY_DIR) && FC_DEPLOY_ENV=$(DEPLOY_ENV) FC_DEPLOY_REGION=$(DEPLOY_REGION) FC_DEPLOY_FUNCTION_PREFIX=$(FUNCTION_PREFIX) FC_RUNTIME=$(FC_RUNTIME) s deploy -t $(SERVERLESS_TEMPLATE) -a $(S_ACCESS) -y

remove:
	cd $(FC_DEPLOY_DIR) && FC_DEPLOY_ENV=$(DEPLOY_ENV) FC_DEPLOY_REGION=$(DEPLOY_REGION) FC_DEPLOY_FUNCTION_PREFIX=$(FUNCTION_PREFIX) FC_RUNTIME=$(FC_RUNTIME) s remove -t $(SERVERLESS_TEMPLATE) -a $(S_ACCESS)

deploy-dev:
	$(MAKE) deploy DEPLOY_ENV=dev

deploy-prod:
	$(MAKE) deploy DEPLOY_ENV=prod

remove-dev:
	$(MAKE) remove DEPLOY_ENV=dev

remove-prod:
	$(MAKE) remove DEPLOY_ENV=prod
