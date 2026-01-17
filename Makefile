# 二进制基础输出目录和名字
BIN = bin
TARGET ?= $(BIN)/go-uigf-merge

# 指定你想支持的平台列表
# 如果不指定，默认包括下面基础列表
# 格式：GOOS/GOARCH
PLATFORMS ?= \
	linux/amd64 \
	linux/arm64 \
	windows/amd64 \
	windows/arm64 \
	darwin/amd64 \
	darwin/arm64

# 声明伪目标
.PHONY: all clean $(PLATFORMS) test

# 默认构建所有
all: $(PLATFORMS)

# 下面的规则会对 PLATFORMS 里的每条执行
# 通过拆分 GOOS 和 GOARCH 自动设置环境变量
$(PLATFORMS):
	@echo "→ Building for $@ ..."
	@os=$(word 1,$(subst /, ,$@)); \
	arch=$(word 2,$(subst /, ,$@)); \
	ext=""; \
	if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
	CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch \
	go build -o "$(TARGET)-$$os-$$arch$$ext" ./cmd

# 运行单元测试
test:
	@echo "→ Running tests..."
	go test ./...

# 清理所有构建产物
clean:
	@echo "→ Cleaning..."
	@rm -rf "$(TARGET)"* $(BIN)