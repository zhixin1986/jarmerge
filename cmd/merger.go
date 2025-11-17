package cmd

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type JarMerger struct {
	verbose         bool
	overwrite       bool
	excludePatterns []string
	processedFiles  map[string]bool
}

func NewJarMerger() *JarMerger {
	return &JarMerger{
		processedFiles: make(map[string]bool),
	}
}

func (jm *JarMerger) SetVerbose(verbose bool) {
	jm.verbose = verbose
}

func (jm *JarMerger) SetOverwrite(overwrite bool) {
	jm.overwrite = overwrite
}

func (jm *JarMerger) SetExcludePatterns(patterns []string) {
	jm.excludePatterns = patterns
}

func (jm *JarMerger) Merge(inputFiles []string, outputFile string) error {
	// 创建输出JAR文件
	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %w", err)
	}
	defer outFile.Close()

	// 创建ZIP写入器
	zipWriter := zip.NewWriter(outFile)
	defer zipWriter.Close()

	// 处理每个输入JAR文件
	for _, inputFile := range inputFiles {
		if jm.verbose {
			fmt.Printf("正在处理: %s\n", inputFile)
		}

		if err := jm.processJarFile(inputFile, zipWriter); err != nil {
			return fmt.Errorf("处理文件 %s 失败: %w", inputFile, err)
		}
	}

	// 添加META-INF/MANIFEST.MF
	if err := jm.createManifest(zipWriter); err != nil {
		return fmt.Errorf("创建清单文件失败: %w", err)
	}

	return nil
}

func (jm *JarMerger) processJarFile(jarFile string, zipWriter *zip.Writer) error {
	reader, err := zip.OpenReader(jarFile)
	if err != nil {
		return fmt.Errorf("打开JAR文件失败: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		// 检查是否应该排除此文件
		if jm.shouldExclude(file.Name) {
			if jm.verbose {
				fmt.Printf("  跳过: %s (被排除)\n", file.Name)
			}
			continue
		}

		// 检查文件是否已经存在
		if jm.processedFiles[file.Name] {
			if !jm.overwrite {
				if jm.verbose {
					fmt.Printf("  跳过: %s (已存在)\n", file.Name)
				}
				continue
			}
		}

		if jm.verbose {
			fmt.Printf("  添加: %s\n", file.Name)
		}

		if err := jm.copyFileToZip(file, zipWriter); err != nil {
			return fmt.Errorf("复制文件 %s 失败: %w", file.Name, err)
		}

		jm.processedFiles[file.Name] = true
	}

	return nil
}

func (jm *JarMerger) copyFileToZip(src *zip.File, zipWriter *zip.Writer) error {
	srcReader, err := src.Open()
	if err != nil {
		return err
	}
	defer srcReader.Close()

	// 创建目标文件头
	header := &zip.FileHeader{
		Name:     src.Name,
		Method:   src.Method,
		Modified: src.Modified,
	}

	// 如果是目录，确保名称以/结尾
	if src.FileInfo().IsDir() {
		header.Name = filepath.ToSlash(header.Name)
		if !strings.HasSuffix(header.Name, "/") {
			header.Name += "/"
		}
	}

	// 创建目标文件写入器
	destWriter, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	// 如果不是目录，复制文件内容
	if !src.FileInfo().IsDir() {
		_, err = io.Copy(destWriter, srcReader)
		if err != nil {
			return err
		}
	}

	return nil
}

func (jm *JarMerger) shouldExclude(fileName string) bool {
	// 总是跳过一些特殊文件
	excludeDefaults := []string{
		"META-INF/MANIFEST.MF",
		"META-INF/*.SF",
		"META-INF/*.DSA",
		"META-INF/*.RSA",
	}

	for _, pattern := range excludeDefaults {
		if matched, _ := filepath.Match(pattern, fileName); matched {
			return true
		}
	}

	// 检查用户定义的排除模式
	for _, pattern := range jm.excludePatterns {
		if matched, _ := filepath.Match(pattern, fileName); matched {
			return true
		}
	}

	return false
}

func (jm *JarMerger) createManifest(zipWriter *zip.Writer) error {
	// 检查是否已经有MANIFEST.MF
	if jm.processedFiles["META-INF/MANIFEST.MF"] {
		return nil
	}

	manifestContent := fmt.Sprintf(`Manifest-Version: 1.0
Created-By: JarMerge Tool
Built-Date: %s

`, time.Now().Format("2006-01-02 15:04:05"))

	header := &zip.FileHeader{
		Name:     "META-INF/MANIFEST.MF",
		Method:   zip.Deflate,
		Modified: time.Now(),
	}

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = writer.Write([]byte(manifestContent))
	return err
}
