# 仓库级 Makefile
#
# 常用流程：
#   初始化 Git hooks：make init
#   全仓生成：make gen
#   全仓检查：make check
#   统一打包：make package
#   Docker 镜像：make docker-build / make docker-push

.PHONY: help init hooks check gen \
	build build-backend build-frontend build-mp-weixin package package-backend package-frontend \
	i18n i18n-check i18n-verify i18n-sync i18n-locale i18n-openapi \
	docker-check docker-buildx-check docker-config docker-build docker-image docker-push docker-push-hw docker-push-harbor docker-run docker-stop \
	tag

# ===== 公共路径与参数 =====

BACKEND_DIR ?= backend
FRONTEND_DIR ?= frontend
PYTHON ?= python3
VERSION ?=
DRY_RUN ?= 0

# ===== 国际化参数 =====

I18N_LOCALE ?=
I18N_SOURCE_LOCALE ?= zh-CN
I18N_LOCALES ?= en-US,zh-TW,ja-JP
I18N_OFFLINE ?= 0
I18N_AUTO_TRANSLATE ?= 1
I18N_AUTO_LOCALIZE ?= $(I18N_AUTO_TRANSLATE)
I18N_MIGRATION_VERSION ?=
OPENAPI_INPUT ?= backend/internal/openapi/assets/openapi.yaml
OPENAPI_OUTPUT_DIR ?= backend/internal/openapi/assets
OPENAPI_I18N_CONTENT ?= backend/internal/i18n/assets $(wildcard frontend/admin/packages/modules/*/src/locales)

# ===== 统一构建与打包参数 =====

CGO_ENABLED ?= 0
GOOS ?= linux
GOARCH ?= amd64
APP_ENV ?= dev
BUILD_FLAGS ?=
BINARY ?= bin/server
BACKEND_PACKAGE_NAME ?= __PROJECT_NAME__-backend-$(GOOS)-$(GOARCH)
BACKEND_ARCHIVE ?= dist/$(BACKEND_PACKAGE_NAME).tar.gz

# ===== Docker 参数 =====

DOCKER ?= docker
DOCKER_CONTEXT ?= backend
DOCKERFILE ?= backend/Dockerfile
DOCKER_PLATFORM ?=
DOCKER_PLATFORMS ?= $(if $(strip $(DOCKER_PLATFORM)),$(DOCKER_PLATFORM),linux/amd64,linux/arm64)
# 将多架构镜像写入本地镜像存储，并使用 Docker media types。
DOCKER_OUTPUT ?= type=image,oci-mediatypes=false,store=true
DOCKER_GOPROXY ?= https://proxy.golang.org,direct
IMAGE ?= __IMAGE_NAME__
PROJECT_VERSION_FILE ?= $(BACKEND_DIR)/internal/const/app.go
PROJECT_VERSION := $(shell sed -n 's/^[[:space:]]*Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$(PROJECT_VERSION_FILE)")
TAG ?= $(PROJECT_VERSION)
# 推送目标包含仓库地址、命名空间和镜像名，标签统一使用 TAG。
DOCKER_PUSH_IMAGE ?=
HARBOR_PUSH_IMAGE ?=
DOCKER_BUILD_ARGS ?=
CONTAINER_NAME ?= __PROJECT_NAME__
DOCKER_NETWORK ?= bridge
DOCKER_HTTP_PORT ?= 7001
DOCKER_GRPC_PORT ?= 6001
DOCKER_DATA_DIR ?= backend/data
DOCKER_LOG_DIR ?= backend/logs
DOCKER_BACKUP_DIR ?= backend/backups
DOCKER_CONFIG_SOURCE_DIR ?= backend/configs
DOCKER_CONFIG_DIR ?= backend/runtime/configs
DOCKER_RUN_ARGS ?=

# ===== 环境初始化 =====

# 初始化仓库 Git hooks；具体工具和依赖由 backend/frontend 各自安装。
init:
	@$(MAKE) hooks

# 启用 Git hooks（提交前执行管理端暂存文件检查）。
hooks:
	@chmod +x scripts/githooks/*
	@git config core.hooksPath scripts/githooks
	@echo "==> Git hooks 已启用: scripts/githooks"

# ===== 全仓生成与检查 =====

# 按后端、前端、语言包和 OpenAPI 的顺序生成全仓产物。
gen:
	@$(MAKE) -C "$(BACKEND_DIR)" gen
	@$(MAKE) -C "$(FRONTEND_DIR)" ts
	@$(MAKE) i18n-sync
	@$(MAKE) i18n-openapi
	@echo "==> 全仓代码与文档产物生成完成"

# 按 Backend、Frontend 和国际化一致性的顺序执行全仓检查。
check:
	@$(MAKE) -C "$(BACKEND_DIR)" check
	@$(MAKE) -C "$(FRONTEND_DIR)" check
	@$(MAKE) i18n-check
	@$(MAKE) i18n-verify
	@echo "==> 全仓检查完成"

# ===== 统一构建与打包 =====

# 只构建后端二进制。
build-backend:
	@$(MAKE) -C "$(BACKEND_DIR)" build \
		CGO_ENABLED="$(CGO_ENABLED)" GOOS="$(GOOS)" GOARCH="$(GOARCH)" \
		BUILD_FLAGS="$(BUILD_FLAGS)" BINARY="$(BINARY)"

# 只构建三个前端 H5 宿主。
build-frontend:
	@$(MAKE) -C "$(FRONTEND_DIR)" build-h5

# 单独构建 uni-app 和 Taro 微信小程序生产包。
build-mp-weixin:
	@$(MAKE) -C "$(FRONTEND_DIR)" build-mp-weixin

# 构建后端二进制和三个前端 H5 宿主。
build: build-backend build-frontend
	@echo "==> 全仓构建完成"

# 打包后端二进制与运行配置。
package-backend:
	@$(MAKE) -C "$(BACKEND_DIR)" package-binary \
		CGO_ENABLED="$(CGO_ENABLED)" GOOS="$(GOOS)" GOARCH="$(GOARCH)" \
		BUILD_FLAGS="$(BUILD_FLAGS)" BINARY="$(BINARY)" \
		PACKAGE_NAME="$(BACKEND_PACKAGE_NAME)" ARCHIVE="$(BACKEND_ARCHIVE)"

# 打包全部前端 npm 包。
package-frontend:
	@$(MAKE) -C "$(FRONTEND_DIR)" package

# 按后端压缩包、前端 npm 包的顺序完成统一打包。
package: package-backend package-frontend
	@echo "==> 全仓发布包已生成"

# ===== 国际化 =====

# 只检查语言包、语言集合和已提交的注册生成物。
i18n-check:
	@$(PYTHON) scripts/sync_locales.py

# 发布前只读校验语言包、SQL 和 OpenAPI 产物。
i18n-verify:
	@$(PYTHON) scripts/verify_i18n.py \
		--source-locale "$(I18N_SOURCE_LOCALE)" \
		--locales "$(I18N_LOCALES)"

# 同步语言包集合、前端注册文件和代码生成语言目录。
i18n-sync:
	@$(PYTHON) scripts/sync_locales.py --write $(if $(strip $(I18N_MIGRATION_VERSION)),--migration-version "$(I18N_MIGRATION_VERSION)",)

# 生成指定语言的固定语言包和动态翻译 SQL。
i18n-locale:
	@test -n "$(I18N_LOCALE)" || (echo "请指定 I18N_LOCALE，例如 make i18n-locale I18N_LOCALE=ja-JP" && exit 1)
	@$(PYTHON) scripts/generate_locale_drafts.py \
		--write \
		--machine \
		--merge \
		--locale "$(I18N_LOCALE)" \
		$(if $(strip $(I18N_MIGRATION_VERSION)),--migration-version "$(I18N_MIGRATION_VERSION)",) \
		$(if $(filter 1 true,$(I18N_OFFLINE)),--offline,)

# 生成 OpenAPI 源文档和多语言 YAML。
i18n-openapi:
	@$(MAKE) -C "$(BACKEND_DIR)" openapi
	@$(PYTHON) scripts/generate_openapi_locales.py \
		--input "$(OPENAPI_INPUT)" \
		--output-dir "$(OPENAPI_OUTPUT_DIR)" \
		--source-locale "$(I18N_SOURCE_LOCALE)" \
		--locale "$(I18N_LOCALES)" \
		$(foreach content,$(OPENAPI_I18N_CONTENT),--i18n-content "$(content)") \
		$(if $(filter 1 true,$(I18N_AUTO_LOCALIZE)),--auto-i18n,) \
		$(if $(filter 1 true,$(I18N_OFFLINE)),--offline,)
	@find "$(OPENAPI_OUTPUT_DIR)" -type f -name '*.yaml' -exec perl -pi -e 's/BaseI18N/BaseI18n/g; s/baseI18N/baseI18n/g' {} +
	@echo "==> OpenAPI v3 多语言文档生成完成"

# 按语言包、OpenAPI 的顺序执行常规国际化生成。
i18n:
	@$(MAKE) i18n-sync
	@$(MAKE) i18n-openapi
	@echo "==> 全仓国际化产物生成完成"

# ===== Docker =====

# 检查 Docker 命令和服务端是否可用。
docker-check:
	@command -v "$(DOCKER)" >/dev/null 2>&1 || (echo "未找到 Docker 命令: $(DOCKER)" && exit 1)
	@"$(DOCKER)" info >/dev/null 2>&1 || (echo "Docker 服务不可用，请确认 Docker Desktop 或 Docker daemon 已启动" && exit 1)
	@echo "==> Docker 可用: $$($(DOCKER) version --format 'client={{.Client.Version}} server={{.Server.Version}}')"

# 检查 Docker Buildx 是否可用。
docker-buildx-check: docker-check
	@"$(DOCKER)" buildx version >/dev/null 2>&1 || (echo "Docker Buildx 不可用，请安装或启用 buildx 插件" && exit 1)

# 初始化可由宿主机修改的容器运行配置。
docker-config:
	@test -d "$(DOCKER_CONFIG_SOURCE_DIR)" || (echo "未找到源配置目录: $(DOCKER_CONFIG_SOURCE_DIR)" && exit 1)
	@if [ ! -d "$(DOCKER_CONFIG_DIR)" ]; then \
		mkdir -p "$(DOCKER_CONFIG_DIR)"; \
		for config_file in "$(DOCKER_CONFIG_SOURCE_DIR)"/*.yaml; do \
			case "$$config_file" in *.dev.yaml|*_local.yaml) continue ;; esac; \
			cp "$$config_file" "$(DOCKER_CONFIG_DIR)/" || exit 1; \
		done; \
		for config_file in data.yaml logger.yaml pprof.yaml registry.yaml key.yaml; do \
			if [ -f "$(DOCKER_CONFIG_DIR)/$$config_file" ]; then \
				perl -pi -e 's/127\.0\.0\.1/host.docker.internal/g; s/localhost/host.docker.internal/g' "$(DOCKER_CONFIG_DIR)/$$config_file"; \
			fi; \
		done; \
		echo "==> Docker 运行配置已初始化: $(DOCKER_CONFIG_DIR)"; \
	fi

# 本地构建先刷新三端 H5，发布工作流直接复用 CI 产物。
docker-build: docker-buildx-check
	@$(MAKE) build-frontend
	@$(MAKE) docker-image

# 使用已构建的三端 H5 和后端源码构建镜像。
docker-image:
	@test -f "$(DOCKERFILE)" || (echo "未找到 Dockerfile: $(DOCKERFILE)" && exit 1)
	@test -n "$(TAG)" || (echo "无法从 $(PROJECT_VERSION_FILE) 读取 Docker 镜像版本，请检查 Version 定义或显式指定 TAG" && exit 1)
	@for app in admin uni-app taro-app; do \
		test -s "$(DOCKER_CONTEXT)/web/$$app/index.html" || { echo "缺少 $$app 的 H5 入口，请先执行 make build-frontend"; exit 1; }; \
	done
	@BUILDKIT_PROGRESS=plain "$(DOCKER)" buildx build $(DOCKER_BUILD_ARGS) \
		--build-arg BUILD_FLAGS="$(BUILD_FLAGS)" \
		--build-arg GOPROXY="$(DOCKER_GOPROXY)" \
		--platform "$(DOCKER_PLATFORMS)" --provenance=false \
		--output "$(DOCKER_OUTPUT)" \
		-f "$(DOCKERFILE)" -t "$(IMAGE):$(TAG)" "$(DOCKER_CONTEXT)"
	@echo "==> Docker 镜像构建完成: $(IMAGE):$(TAG) ($(DOCKER_PLATFORMS))"

# 按已配置的目标推送本地镜像，保留本地标签供运行和重试。
docker-push:
	@test -n "$(strip $(DOCKER_PUSH_IMAGE) $(HARBOR_PUSH_IMAGE))" || (echo "请设置 DOCKER_PUSH_IMAGE 或 HARBOR_PUSH_IMAGE" && exit 1)
	@$(MAKE) $(if $(strip $(DOCKER_PUSH_IMAGE)),docker-push-hw) $(if $(strip $(HARBOR_PUSH_IMAGE)),docker-push-harbor)

# 只推送到华为云 SWR。
docker-push-hw: PUSH_IMAGE = $(DOCKER_PUSH_IMAGE)
# 只推送到 Harbor。
docker-push-harbor: PUSH_IMAGE = $(HARBOR_PUSH_IMAGE)

docker-push-hw docker-push-harbor: docker-check
	@test -n "$(strip $(PUSH_IMAGE))" || (echo "请设置 $(if $(filter docker-push-hw,$@),DOCKER_PUSH_IMAGE,HARBOR_PUSH_IMAGE)" && exit 1)
	@test -n "$(TAG)" || (echo "无法从 $(PROJECT_VERSION_FILE) 读取镜像版本，请指定 TAG" && exit 1)
	@"$(DOCKER)" image inspect "$(IMAGE):$(TAG)" >/dev/null 2>&1 || (echo "未找到 $(IMAGE):$(TAG)，请先执行 make docker-build" && exit 1)
	@"$(DOCKER)" tag "$(IMAGE):$(TAG)" "$(PUSH_IMAGE):$(TAG)"
	@"$(DOCKER)" push "$(PUSH_IMAGE):$(TAG)"
	@echo "==> Docker 镜像已推送: $(PUSH_IMAGE):$(TAG)"

# 使用宿主机数据和配置目录启动容器。
docker-run: docker-check docker-config
	@test -n "$(TAG)" || (echo "无法从 $(PROJECT_VERSION_FILE) 读取 Docker 镜像版本，请检查 Version 定义或显式指定 TAG" && exit 1)
	@"$(DOCKER)" image inspect "$(IMAGE):$(TAG)" >/dev/null 2>&1 || (echo "未找到 Docker 镜像: $(IMAGE):$(TAG)，请先执行 make docker-build" && exit 1)
	@test -d "$(DOCKER_CONFIG_DIR)" || (echo "未找到宿主机配置目录: $(DOCKER_CONFIG_DIR)" && exit 1)
	@mkdir -p "$(DOCKER_DATA_DIR)"
	@mkdir -p "$(DOCKER_LOG_DIR)" "$(DOCKER_BACKUP_DIR)"
	@if "$(DOCKER)" container inspect "$(CONTAINER_NAME)" >/dev/null 2>&1; then \
		container_status=$$("$(DOCKER)" container inspect -f '{{.State.Status}}' "$(CONTAINER_NAME)"); \
		if [ "$$container_status" = "running" ]; then \
			echo "容器正在运行: $(CONTAINER_NAME)，请先执行 make docker-stop"; \
			exit 1; \
		fi; \
		"$(DOCKER)" container rm "$(CONTAINER_NAME)" >/dev/null; \
		echo "==> 已移除已停止容器: $(CONTAINER_NAME)"; \
	fi
	@"$(DOCKER)" run -d \
		--name "$(CONTAINER_NAME)" \
		--restart unless-stopped \
		--network "$(DOCKER_NETWORK)" \
		--add-host "host.docker.internal:host-gateway" \
		-e APP_ENV="$(APP_ENV)" \
		-e VAULT_TOKEN \
		-p "$(DOCKER_HTTP_PORT):7001" \
		-p "$(DOCKER_GRPC_PORT):6001" \
		-v "$(abspath $(DOCKER_DATA_DIR)):/app/data" \
		-v "$(abspath $(DOCKER_LOG_DIR)):/app/logs" \
		-v "$(abspath $(DOCKER_BACKUP_DIR)):/app/backups" \
		-v "$(abspath $(DOCKER_CONFIG_DIR)):/app/configs:ro" \
		$(DOCKER_RUN_ARGS) \
		"$(IMAGE):$(TAG)" \
		./server -c ./configs -e "$(APP_ENV)"
	@echo "==> Docker 容器已启动: $(CONTAINER_NAME)"
	@echo "==> HTTP: http://127.0.0.1:$(DOCKER_HTTP_PORT)"
	@echo "==> gRPC: 127.0.0.1:$(DOCKER_GRPC_PORT)"

# 停止本地 Docker 容器并保留容器数据。
docker-stop: docker-check
	@if ! "$(DOCKER)" container inspect "$(CONTAINER_NAME)" >/dev/null 2>&1; then \
		echo "容器不存在: $(CONTAINER_NAME)"; \
	elif [ "$$($(DOCKER) container inspect -f '{{.State.Status}}' "$(CONTAINER_NAME)")" != "running" ]; then \
		echo "容器已停止: $(CONTAINER_NAME)"; \
	else \
		"$(DOCKER)" stop "$(CONTAINER_NAME)"; \
		echo "==> Docker 容器已停止: $(CONTAINER_NAME)"; \
	fi

# ===== 发布 =====

# 统一升级、提交并发布根项目和 Backend tag。
tag:
	@$(MAKE) i18n-check
	@$(MAKE) i18n-verify
	@$(PYTHON) scripts/tag_release.py $(if $(strip $(VERSION)),--version "$(VERSION)",) $(if $(filter 1,$(DRY_RUN)),--dry-run,)

# ===== 帮助 =====

# 查看仓库级目标及可覆盖参数。
help:
	@echo ""
	@echo "常用流程:"
	@echo "  make init                         初始化 Git hooks"
	@echo "  make gen                          生成后端、前端和文档产物"
	@echo "  make check                        执行 Backend、Frontend 和国际化检查"
	@echo "  make build                        构建后端和三个前端 H5 宿主"
	@echo "  make build-mp-weixin              构建 uni-app 和 Taro 微信小程序"
	@echo "  make package                      生成后端压缩包和全部 npm 包"
	@echo "  make docker-build                 构建三端 H5 和 AMD64、ARM64 双架构镜像"
	@echo "  make docker-push                  推送到已配置的 SWR 或 Harbor 仓库"
	@echo "  make tag VERSION=0.0.1            发布根项目和 Backend tag（会提交并推送）"
	@echo ""
	@echo "可用目标:"
	@awk '/^[a-zA-Z\-_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m  %-20s\033[0m %s\n", helpCommand, helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)
	@echo ""
	@echo "常用参数（命令行使用 参数=值 覆盖）:"
	@printf "  %-24s %s\n" "VERSION" "发布版本；为空时由发布脚本决定"
	@printf "  %-24s %s\n" "DRY_RUN" "设为 1 时仅预览发布版本，不修改文件、不提交、不推送"
	@printf "  %-24s %s\n" "GOOS / GOARCH" "后端二进制目标平台，当前: $(GOOS) / $(GOARCH)"
	@printf "  %-24s %s\n" "APP_ENV" "Docker 容器运行环境，当前: $(APP_ENV)"
	@printf "  %-24s %s\n" "BINARY" "后端二进制输出，当前: $(BINARY)"
	@printf "  %-24s %s\n" "BACKEND_ARCHIVE" "后端目录内压缩包输出，当前: $(BACKEND_ARCHIVE)"
	@printf "  %-24s %s\n" "I18N_LOCALES" "目标语言，当前: $(I18N_LOCALES)"
	@printf "  %-24s %s\n" "I18N_SOURCE_LOCALE" "源语言，当前: $(I18N_SOURCE_LOCALE)"
	@printf "  %-24s %s\n" "I18N_OFFLINE" "设为 1 时离线生成"
	@printf "  %-24s %s\n" "I18N_AUTO_LOCALIZE" "OpenAPI 是否自动翻译，当前: $(I18N_AUTO_LOCALIZE)"
	@printf "  %-24s %s\n" "IMAGE / TAG" "Docker 镜像，当前: $(IMAGE):$(TAG)"
	@printf "  %-24s %s\n" "DOCKER_CONTEXT" "Docker 构建上下文，当前: $(DOCKER_CONTEXT)"
	@printf "  %-24s %s\n" "DOCKERFILE" "Dockerfile 路径，当前: $(DOCKERFILE)"
	@printf "  %-24s %s\n" "DOCKER_PLATFORMS" "镜像平台列表，当前: $(DOCKER_PLATFORMS)"
	@printf "  %-24s %s\n" "DOCKER_PLATFORM" "单平台参数，例如 linux/amd64"
	@printf "  %-24s %s\n" "DOCKER_GOPROXY" "镜像内 Go 模块代理"
	@printf "  %-24s %s\n" "DOCKER_OUTPUT" "Buildx 输出，当前: $(DOCKER_OUTPUT)"
	@printf "  %-24s %s\n" "DOCKER_PUSH_IMAGE" "SWR 镜像路径，不含标签"
	@printf "  %-24s %s\n" "HARBOR_PUSH_IMAGE" "Harbor 镜像路径，不含标签"
	@printf "  %-24s %s\n" "CONTAINER_NAME" "Docker 容器名，当前: $(CONTAINER_NAME)"
	@printf "  %-24s %s\n" "DOCKER_NETWORK" "Docker 网络，当前: $(DOCKER_NETWORK)"
	@printf "  %-24s %s\n" "DOCKER_HTTP_PORT" "宿主机 HTTP 端口，当前: $(DOCKER_HTTP_PORT)"
	@printf "  %-24s %s\n" "DOCKER_GRPC_PORT" "宿主机 gRPC 端口，当前: $(DOCKER_GRPC_PORT)"
	@printf "  %-24s %s\n" "DOCKER_DATA_DIR" "宿主机数据目录，当前: $(DOCKER_DATA_DIR)"
	@printf "  %-24s %s\n" "DOCKER_LOG_DIR" "宿主机日志目录，当前: $(DOCKER_LOG_DIR)"
	@printf "  %-24s %s\n" "DOCKER_BACKUP_DIR" "宿主机备份目录，当前: $(DOCKER_BACKUP_DIR)"
	@printf "  %-24s %s\n" "DOCKER_CONFIG_SOURCE_DIR" "Docker 配置源目录，当前: $(DOCKER_CONFIG_SOURCE_DIR)"
	@printf "  %-24s %s\n" "DOCKER_CONFIG_DIR" "宿主机配置目录，当前: $(DOCKER_CONFIG_DIR)"
	@echo ""
	@echo "更多命令:"
	@echo "  make -C backend help              查看 Backend 命令"
	@echo "  make -C frontend help             查看 Frontend 命令"

.DEFAULT_GOAL := help
