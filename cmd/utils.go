package cmd

import (
	"archive/zip"
	"fmt"
	"os"
	"strings"
)

// JarLister 用于列出JAR文件内容
type JarLister struct {
	verbose bool
}

func NewJarLister() *JarLister {
	return &JarLister{}
}

func (jl *JarLister) SetVerbose(verbose bool) {
	jl.verbose = verbose
}

func (jl *JarLister) ListJarContents(jarFile string) error {
	reader, err := zip.OpenReader(jarFile)
	if err != nil {
		return fmt.Errorf("无法打开JAR文件: %w", err)
	}
	defer reader.Close()

	fmt.Printf("\n=== %s ===\n", jarFile)
	fmt.Printf("文件数量: %d\n\n", len(reader.File))

	if jl.verbose {
		fmt.Printf("%-10s %-20s %-15s %s\n", "大小", "修改时间", "压缩比", "文件名")
		fmt.Println(strings.Repeat("-", 80))
	}

	var totalSize, totalCompressed uint64
	dirCount, fileCount := 0, 0

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			dirCount++
			if jl.verbose {
				fmt.Printf("%-10s %-20s %-15s %s/\n",
					"<DIR>",
					file.Modified.Format("2006-01-02 15:04:05"),
					"-",
					file.Name)
			}
		} else {
			fileCount++
			totalSize += file.UncompressedSize64
			totalCompressed += file.CompressedSize64

			if jl.verbose {
				ratio := float64(file.CompressedSize64) / float64(file.UncompressedSize64) * 100
				if file.UncompressedSize64 == 0 {
					ratio = 0
				}
				fmt.Printf("%-10s %-20s %-15s %s\n",
					formatSize(file.UncompressedSize64),
					file.Modified.Format("2006-01-02 15:04:05"),
					fmt.Sprintf("%.1f%%", ratio),
					file.Name)
			}
		}
	}

	if jl.verbose {
		fmt.Println(strings.Repeat("-", 80))
	}

	fmt.Printf("\n统计信息:\n")
	fmt.Printf("  目录: %d\n", dirCount)
	fmt.Printf("  文件: %d\n", fileCount)
	fmt.Printf("  总大小: %s\n", formatSize(totalSize))
	if jl.verbose && totalCompressed > 0 {
		ratio := float64(totalCompressed) / float64(totalSize) * 100
		fmt.Printf("  压缩后: %s (%.1f%%)\n", formatSize(totalCompressed), ratio)
	}

	return nil
}

// JarValidator 用于验证JAR文件
type JarValidator struct {
	verbose bool
}

func NewJarValidator() *JarValidator {
	return &JarValidator{}
}

func (jv *JarValidator) SetVerbose(verbose bool) {
	jv.verbose = verbose
}

func (jv *JarValidator) ValidateJar(jarFile string) error {
	// 检查文件是否存在
	if _, err := os.Stat(jarFile); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在")
	}

	// 尝试打开ZIP文件
	reader, err := zip.OpenReader(jarFile)
	if err != nil {
		return fmt.Errorf("无法打开为ZIP文件: %w", err)
	}
	defer reader.Close()

	if jv.verbose {
		fmt.Printf("验证 %s...\n", jarFile)
	}

	issues := []string{}
	hasManifest := false
	fileCount := 0

	// 检查每个文件
	for _, file := range reader.File {
		fileCount++

		// 检查文件名
		if file.Name == "META-INF/MANIFEST.MF" {
			hasManifest = true

			// 验证清单文件
			if err := jv.validateManifest(file); err != nil {
				issues = append(issues, fmt.Sprintf("清单文件问题: %v", err))
			}
		}

		// 检查文件完整性
		if err := jv.validateFileIntegrity(file); err != nil {
			issues = append(issues, fmt.Sprintf("文件 %s 损坏: %v", file.Name, err))
		}
	}

	if fileCount == 0 {
		issues = append(issues, "JAR文件为空")
	}

	if !hasManifest {
		issues = append(issues, "缺少META-INF/MANIFEST.MF文件")
	}

	if len(issues) > 0 {
		return fmt.Errorf("发现 %d 个问题: %s", len(issues), strings.Join(issues, "; "))
	}

	if jv.verbose {
		fmt.Printf("  ✓ 文件结构正确\n")
		fmt.Printf("  ✓ 包含 %d 个文件\n", fileCount)
		fmt.Printf("  ✓ 清单文件存在\n")
	}

	return nil
}

func (jv *JarValidator) validateManifest(file *zip.File) error {
	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	// 这里可以添加更多的清单文件验证逻辑
	// 比如检查Manifest-Version, Main-Class等
	return nil
}

func (jv *JarValidator) validateFileIntegrity(file *zip.File) error {
	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	// 尝试读取文件内容来验证完整性
	buffer := make([]byte, 1024)
	for {
		_, err := reader.Read(buffer)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return err
		}
	}

	return nil
}

func formatSize(size uint64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}
