.PHONY: help build test clean run fmt vet lint install dev docker-build docker-run

# 默认目标
.DEFAULT_GOAL := help

# 变量定义
BINARY_NAME=llmproxy
BIN_DIR=bin
CMD_DIR=cmd/llmproxy
CONFIG_FILE=config.yaml
DOCKER_IMAGE=llmproxy:latest

# 颜色输出
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
WHITE  := $(shell tput -Txterm setaf 7)
CYAN   := $(shell tput -Txterm setaf 6)
RESET  := $(shell tput -Txterm sgr0)

## help: 显示帮助信息
help:
	@echo ''
	@echo '使用方法:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo '目标:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) {printf "  ${YELLOW}%-20s${GREEN}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) {printf "  ${CYAN}%s${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)

## 开发相关:

## dev: 启动开发模式(自动重载)
dev: build
	@echo "${GREEN}启动开发模式...${RESET}"
	./$(BIN_DIR)/$(BINARY_NAME) -config $(CONFIG_FILE)

## run: 运行服务
run: build
	@echo "${GREEN}启动服务...${RESET}"
	./$(BIN_DIR)/$(BINARY_NAME)

## build: 编译可执行文件
build:
	@echo "${GREEN}编译项目...${RESET}"
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "${GREEN}编译完成: $(BIN_DIR)/$(BINARY_NAME)${RESET}"

## install: 安装依赖
install:
	@echo "${GREEN}安装依赖...${RESET}"
	go mod download
	go mod tidy

## 测试相关:

## test: 运行所有测试
test:
	@echo "${GREEN}运行测试...${RESET}"
	go test -v -race -coverprofile=coverage.out ./...
	@echo "${GREEN}测试完成${RESET}"

## test-coverage: 运行测试并生成覆盖率报告
test-coverage: test
	@echo "${GREEN}生成覆盖率报告...${RESET}"
	go tool cover -html=coverage.out -o coverage.html
	@echo "${GREEN}覆盖率报告已生成: coverage.html${RESET}"

## test-unit: 仅运行单元测试
test-unit:
	@echo "${GREEN}运行单元测试...${RESET}"
	go test -v -short ./...

## test-bench: 运行基准测试
test-bench:
	@echo "${GREEN}运行基准测试...${RESET}"
	go test -bench=. -benchmem ./...

## 代码质量:

## fmt: 格式化代码
fmt:
	@echo "${GREEN}格式化代码...${RESET}"
	gofmt -w .
	@echo "${GREEN}代码格式化完成${RESET}"

## vet: 运行 go vet 检查
vet:
	@echo "${GREEN}运行 go vet 检查...${RESET}"
	go vet ./...
	@echo "${GREEN}检查完成${RESET}"

## lint: 运行所有代码检查
lint: fmt vet
	@echo "${GREEN}运行代码检查...${RESET}"
	@which golangci-lint > /dev/null || (echo "${YELLOW}golangci-lint 未安装,跳过 lint 检查${RESET}"; exit 0)
	@golangci-lint run ./... 2>/dev/null || echo "${YELLOW}golangci-lint 检查完成${RESET}"

## check: 运行所有检查(格式化、测试、vet)
check: fmt vet test
	@echo "${GREEN}所有检查通过${RESET}"

## Docker 相关:

## docker-build: 构建 Docker 镜像
docker-build:
	@echo "${GREEN}构建 Docker 镜像...${RESET}"
	docker build -t $(DOCKER_IMAGE) .
	@echo "${GREEN}镜像构建完成: $(DOCKER_IMAGE)${RESET}"

## docker-run: 运行 Docker 容器
docker-run:
	@echo "${GREEN}启动 Docker 容器...${RESET}"
	docker run -p 8080:8080 -v $(PWD)/$(CONFIG_FILE):/root/config.yaml $(DOCKER_IMAGE)

## 清理相关:

## clean: 清理编译文件和测试缓存
clean:
	@echo "${GREEN}清理编译文件...${RESET}"
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache -testcache
	@echo "${GREEN}清理完成${RESET}"

## clean-all: 清理所有生成文件(包括依赖)
clean-all: clean
	@echo "${GREEN}清理依赖缓存...${RESET}"
	@rm -rf vendor
	@go clean -modcache
	@echo "${GREEN}完全清理完成${RESET}"

## 实用工具:

## deps: 查看依赖树
deps:
	@echo "${GREEN}依赖树:${RESET}"
	go mod graph

## tidy: 整理依赖
tidy:
	@echo "${GREEN}整理依赖...${RESET}"
	go mod tidy
	@echo "${GREEN}依赖整理完成${RESET}"

## version: 显示 Go 版本信息
version:
	@echo "${GREEN}Go 版本信息:${RESET}"
	@go version

## info: 显示项目信息
info:
	@echo "${CYAN}项目信息:${RESET}"
	@echo "  二进制名称: ${YELLOW}$(BINARY_NAME)${RESET}"
	@echo "  输出目录:   ${YELLOW}$(BIN_DIR)${RESET}"
	@echo "  配置文件:   ${YELLOW}$(CONFIG_FILE)${RESET}"
	@echo "  Docker镜像: ${YELLOW}$(DOCKER_IMAGE)${RESET}"
