.PHONY: all build run test clean docker-build docker-run docker-stop install-deps

# 变量定义
BINARY_NAME=callback-service
BUILD_DIR=bin
CONFIG_FILE=config.yaml

# Go相关变量
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# 所有目标
all: build

# 安装依赖
install-deps:
	$(GOMOD) download
	$(GOMOD) tidy

# 构建
build:
	mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go

# 运行
run:
	$(GORUN) cmd/server/main.go -config $(CONFIG_FILE)

# 运行（使用编译后的二进制文件）
run-bin: build
	./$(BUILD_DIR)/$(BINARY_NAME) -config $(CONFIG_FILE)

# 测试
test:
	$(GOTEST) -v ./...

# 测试（覆盖率）
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# 代码格式化
fmt:
	$(GOCMD) fmt ./...

# 代码检查
vet:
	$(GOCMD) vet ./...

# 清理
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# 初始化数据库
init-db:
	mysql -u root -p wechat_contacts < sql/init.sql

# Docker构建
docker-build:
	docker build -t callback-service:latest .

# Docker运行（使用docker-compose）
docker-up:
	docker-compose up -d

# Docker停止
docker-down:
	docker-compose down

# Docker日志
docker-logs:
	docker-compose logs -f callback-service

# Docker重启
docker-restart:
	docker-compose restart callback-service

# 安装为系统服务
install-service: build
	sudo cp systemd/callback-service.service /etc/systemd/system/
	sudo systemctl daemon-reload
	sudo systemctl enable callback-service
	@echo "Service installed. Edit /etc/systemd/system/callback-service.service before starting."
	@echo "Start with: sudo systemctl start callback-service"

# 卸载系统服务
uninstall-service:
	sudo systemctl stop callback-service || true
	sudo systemctl disable callback-service || true
	sudo rm /etc/systemd/system/callback-service.service
	sudo systemctl daemon-reload
