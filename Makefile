.PHONY: build test clean install demo cross-compile help

# 默认目标
.DEFAULT_GOAL := help

# 构建二进制文件
build:
	@echo "构建JAR合并工具..."
	go build -ldflags "-s -w" -o jarmerge .

# 运行测试
test:
	@echo "运行测试..."
	go test ./... -v

# 清理生成的文件
clean:
	@echo "清理文件..."
	rm -f jarmerge jarmerge-* *.jar
	rm -rf demo

# 安装到GOPATH/bin
install:
	@echo "安装到系统..."
	go install .

# 运行演示
demo: build
	@echo "运行演示..."
	chmod +x demo.sh
	./demo.sh

# 交叉编译
cross-compile: clean
	@echo "交叉编译..."
	@echo "编译Linux版本..."
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o jarmerge-linux .
	@echo "编译Windows版本..."
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o jarmerge.exe .
	@echo "编译macOS版本..."
	GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o jarmerge-mac .
	@echo "编译ARM64版本..."
	GOOS=linux GOARCH=arm64 go build -ldflags "-s -w" -o jarmerge-linux-arm64 .

# 格式化代码
fmt:
	@echo "格式化代码..."
	go fmt ./...

# 代码检查
lint:
	@echo "代码检查..."
	go vet ./...

# 下载依赖
deps:
	@echo "下载依赖..."
	go mod tidy
	go mod download

# 显示帮助
help:
	@echo "可用的命令："
	@echo "  build         - 构建二进制文件"
	@echo "  test          - 运行测试"
	@echo "  clean         - 清理生成的文件"
	@echo "  install       - 安装到系统"
	@echo "  demo          - 运行演示"
	@echo "  cross-compile - 交叉编译所有平台"
	@echo "  fmt           - 格式化代码"
	@echo "  lint          - 代码检查"
	@echo "  deps          - 下载依赖"
	@echo "  help          - 显示此帮助信息"
