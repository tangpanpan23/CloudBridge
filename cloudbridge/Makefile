# CloudBridge Makefile

.PHONY: help build clean test docker-build docker-push deploy dev prod

# 默认目标
help: ## 显示帮助信息
	@echo "CloudBridge - 企业微信与云信IM智能互通平台"
	@echo ""
	@echo "可用命令:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# 构建相关
build: ## 构建所有服务
	@echo "构建所有服务..."
	@cd app/rpc/ai && go build -o ../../../bin/ai-service ai.go
	@cd app/rpc/im && go build -o ../../../bin/im-service im.go
	@cd app/api/gateway && go build -o ../../../bin/gateway-api gateway.go
	@cd app/api/admin && go build -o ../../../bin/admin-api admin.go
	@echo "构建完成"

build-gateway: ## 构建消息网关服务
	@echo "构建消息网关服务..."
	@cd app/api/gateway && go build -o ../../../bin/gateway-api gateway.go

build-admin: ## 构建管理后台服务
	@echo "构建管理后台服务..."
	@cd app/api/admin && go build -o ../../../bin/admin-api admin.go

build-ai: ## 构建AI服务
	@echo "构建AI服务..."
	@cd app/rpc/ai && go build -o ../../../bin/ai-service ai.go

build-im: ## 构建IM服务
	@echo "构建IM服务..."
	@cd app/rpc/im && go build -o ../../../bin/im-service im.go

# 清理
clean: ## 清理构建产物
	@echo "清理构建产物..."
	@rm -rf bin/
	@echo "清理完成"

# 测试
test: ## 运行测试
	@echo "运行测试..."
	@go test ./...

test-coverage: ## 运行测试并生成覆盖率报告
	@echo "运行测试并生成覆盖率报告..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# Docker相关
docker-build: ## 构建Docker镜像
	@echo "构建Docker镜像..."
	@docker build -t cloudbridge/gateway:latest -f deploy/docker/gateway.Dockerfile .
	@docker build -t cloudbridge/admin:latest -f deploy/docker/admin.Dockerfile .
	@docker build -t cloudbridge/ai:latest -f deploy/docker/ai.Dockerfile .
	@docker build -t cloudbridge/im:latest -f deploy/docker/im.Dockerfile .
	@echo "Docker镜像构建完成"

docker-push: ## 推送Docker镜像
	@echo "推送Docker镜像..."
	@docker push cloudbridge/gateway:latest
	@docker push cloudbridge/admin:latest
	@docker push cloudbridge/ai:latest
	@docker push cloudbridge/im:latest
	@echo "Docker镜像推送完成"

# 数据库相关
db-migrate: ## 执行数据库迁移
	@echo "执行数据库迁移..."
	@mysql -u root -p cloudbridge < database/migrations/001_initial_schema.sql
	@echo "数据库迁移完成"

db-seed: ## 填充测试数据
	@echo "填充测试数据..."
	@mysql -u root -p cloudbridge < database/migrations/002_seed_data.sql
	@echo "测试数据填充完成"

# 开发环境
dev: ## 启动开发环境
	@echo "启动开发环境..."
	@docker-compose -f deploy/docker-compose.dev.yml up -d
	@echo "开发环境已启动"

dev-stop: ## 停止开发环境
	@echo "停止开发环境..."
	@docker-compose -f deploy/docker-compose.dev.yml down
	@echo "开发环境已停止"

# 生产环境
prod: ## 构建生产环境
	@echo "构建生产环境..."
	@make build
	@make docker-build
	@echo "生产环境构建完成"

deploy: ## 部署到生产环境
	@echo "部署到生产环境..."
	@docker-compose -f deploy/docker-compose.prod.yml up -d
	@echo "生产环境部署完成"

# 代码质量
lint: ## 运行代码检查
	@echo "运行代码检查..."
	@golangci-lint run

fmt: ## 格式化代码
	@echo "格式化代码..."
	@go fmt ./...
	@gofmt -s -w .

# 生成代码
gen-api: ## 生成API代码
	@echo "生成API代码..."
	@goctl api go -api app/api/desc/api.api -dir app/api -style goZero

gen-rpc: ## 生成RPC代码
	@echo "生成RPC代码..."
	@goctl rpc protoc app/rpc/ai/ai.proto --go_out=./app/rpc/ai --go-grpc_out=./app/rpc/ai --zrpc_out=./app/rpc/ai
	@goctl rpc protoc app/rpc/im/im.proto --go_out=./app/rpc/im --go-grpc_out=./app/rpc/im --zrpc_out=./app/rpc/im

gen-model: ## 生成数据模型
	@echo "生成数据模型..."
	@goctl model mysql ddl -src=database/migrations/001_initial_schema.sql -dir=app/model/hps -c

# 文档
docs: ## 生成API文档
	@echo "生成API文档..."
	@goctl api doc --dir app/api/desc
	@echo "API文档已生成"

# 依赖管理
deps: ## 下载依赖
	@echo "下载依赖..."
	@go mod download
	@go mod tidy

deps-update: ## 更新依赖
	@echo "更新依赖..."
	@go get -u ./...
	@go mod tidy

# 版本信息
version: ## 显示版本信息
	@echo "CloudBridge v1.0.0"
	@echo "构建时间: $(shell date)"
	@echo "Go版本: $(shell go version)"
	@echo "Git提交: $(shell git rev-parse --short HEAD)"

# 健康检查
health: ## 健康检查
	@echo "执行健康检查..."
	@curl -f http://localhost:8080/api/common/ping || echo "网关服务未运行"
	@curl -f http://localhost:8081/api/admin/health || echo "管理后台未运行"
	@echo "健康检查完成"
