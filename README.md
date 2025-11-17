# JarMerge - JAR包合并工具

一个用Go语言编写的JAR包合并工具，可以将多个JAR文件合并为一个JAR文件。

## 功能特性

- ✅ 合并多个JAR文件到单个输出文件
- ✅ 处理重复文件（支持跳过或覆盖模式）
- ✅ 排除特定文件模式
- ✅ 详细的日志输出
- ✅ 自动处理META-INF清单文件
- ✅ 保持文件结构和属性

## 安装

### 从源代码构建

```bash
git clone <repository-url>
cd JarMerge
go build -o jarmerge
```

### 使用Go install安装

```bash
go install github.com/zhixin1986/jarmerge@latest
```

## 使用方法

### 基本用法

```bash
# 合并两个JAR文件
./jarmerge merge app.jar lib.jar -o combined.jar

# 合并多个JAR文件
./jarmerge merge app.jar lib1.jar lib2.jar lib3.jar -o merged.jar
```

### 高级选项

```bash
# 显示详细信息
./jarmerge merge app.jar lib.jar -o output.jar -v

# 覆盖重复文件（默认跳过）
./jarmerge merge app.jar lib.jar -o output.jar --overwrite

# 排除特定文件模式
./jarmerge merge app.jar lib.jar -o output.jar --exclude "*.properties" --exclude "config/*"
```

## 命令行参数

| 参数 | 短参数 | 描述 | 默认值 |
|------|--------|------|---------|
| `--output` | `-o` | 输出JAR文件名 | `merged.jar` |
| `--verbose` | `-v` | 显示详细信息 | `false` |
| `--overwrite` | | 覆盖重复文件 | `false` |
| `--exclude` | | 排除文件模式（可多次使用） | `[]` |

## 自动排除的文件

工具会自动排除以下文件，以避免签名冲突：

- `META-INF/MANIFEST.MF`
- `META-INF/*.SF`
- `META-INF/*.DSA`
- `META-INF/*.RSA`

合并完成后，会自动生成新的MANIFEST.MF文件。

## 使用示例

### 示例1：合并Spring Boot应用和依赖

```bash
./jarmerge merge myapp.jar spring-boot-starter.jar spring-boot-autoconfigure.jar -o fat-app.jar -v
```

### 示例2：排除配置文件

```bash
./jarmerge merge app.jar lib.jar -o merged.jar --exclude "*.properties" --exclude "application.yml"
```

### 示例3：覆盖模式合并

```bash
./jarmerge merge base.jar patch.jar -o updated.jar --overwrite -v
```

## 构建和测试

### 构建

```bash
# 构建当前平台
go build -o jarmerge

# 交叉编译
GOOS=windows GOARCH=amd64 go build -o jarmerge.exe
GOOS=linux GOARCH=amd64 go build -o jarmerge-linux
GOOS=darwin GOARCH=amd64 go build -o jarmerge-mac
```

### 测试

```bash
go test ./...
```

### 运行示例

```bash
# 首先创建一些测试JAR文件
mkdir test-jars
echo "test content 1" > test-jars/file1.txt
echo "test content 2" > test-jars/file2.txt

# 创建测试JAR（需要jar命令或zip）
cd test-jars
zip test1.jar file1.txt
zip test2.jar file2.txt
cd ..

# 合并测试
./jarmerge merge test-jars/test1.jar test-jars/test2.jar -o test-merged.jar -v
```

## 注意事项

1. **文件冲突处理**：默认情况下，如果多个JAR中存在同名文件，后面的文件会被跳过。使用`--overwrite`参数可以覆盖已存在的文件。

2. **签名文件**：工具会自动排除数字签名相关的文件，避免签名验证失败。

3. **大文件处理**：对于大型JAR文件，建议使用`-v`参数监控处理进度。

4. **依赖管理**：工具只是简单的文件合并，不会处理复杂的依赖关系或类路径冲突。

## 贡献

欢迎提交Issue和Pull Request！

## 许可证

MIT License
