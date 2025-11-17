package cmd

import (
	"archive/zip"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestJarMerger_Merge(t *testing.T) {
	// 创建临时目录
	tempDir, err := ioutil.TempDir("", "jarmerge_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	// 创建测试JAR文件
	jar1 := filepath.Join(tempDir, "test1.jar")
	jar2 := filepath.Join(tempDir, "test2.jar")
	output := filepath.Join(tempDir, "merged.jar")

	if err := createTestJar(jar1, map[string]string{
		"file1.txt":     "content1",
		"shared.txt":    "shared1",
		"dir1/file.txt": "dir1content",
	}); err != nil {
		t.Fatal(err)
	}

	if err := createTestJar(jar2, map[string]string{
		"file2.txt":     "content2",
		"shared.txt":    "shared2",
		"dir2/file.txt": "dir2content",
	}); err != nil {
		t.Fatal(err)
	}

	// 测试合并
	merger := NewJarMerger()
	err = merger.Merge([]string{jar1, jar2}, output)
	if err != nil {
		t.Fatalf("合并失败: %v", err)
	}

	// 验证输出
	reader, err := zip.OpenReader(output)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	files := make(map[string]bool)
	for _, file := range reader.File {
		files[file.Name] = true
	}

	// 检查预期文件
	expectedFiles := []string{
		"file1.txt",
		"file2.txt",
		"shared.txt", // 应该只有一个（第一个）
		"dir1/file.txt",
		"dir2/file.txt",
		"META-INF/MANIFEST.MF",
	}

	for _, expected := range expectedFiles {
		if !files[expected] {
			t.Errorf("预期文件 %s 不存在", expected)
		}
	}
}

func TestJarMerger_ExcludePatterns(t *testing.T) {
	tempDir, err := ioutil.TempDir("", "jarmerge_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	jar1 := filepath.Join(tempDir, "test1.jar")
	output := filepath.Join(tempDir, "merged.jar")

	if err := createTestJar(jar1, map[string]string{
		"file1.txt":         "content1",
		"config.properties": "config",
		"temp.log":          "log",
	}); err != nil {
		t.Fatal(err)
	}

	merger := NewJarMerger()
	merger.SetExcludePatterns([]string{"*.properties", "*.log"})

	err = merger.Merge([]string{jar1}, output)
	if err != nil {
		t.Fatalf("合并失败: %v", err)
	}

	// 验证排除的文件不存在
	reader, err := zip.OpenReader(output)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.Name == "config.properties" || file.Name == "temp.log" {
			t.Errorf("排除的文件 %s 仍然存在", file.Name)
		}
	}
}

func createTestJar(filename string, files map[string]string) error {
	zipFile, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for name, content := range files {
		writer, err := zipWriter.Create(name)
		if err != nil {
			return err
		}
		_, err = writer.Write([]byte(content))
		if err != nil {
			return err
		}
	}

	return nil
}
