package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Long:  "显示JAR合并工具的版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("JarMerge v1.0.0")
		fmt.Println("一个用Go语言编写的JAR包合并工具")
		fmt.Println("GitHub: https://github.com/zhixin1986/jarmerge")
	},
}

var listCmd = &cobra.Command{
	Use:   "list [jar文件]",
	Short: "列出JAR文件内容",
	Long:  "列出指定JAR文件中包含的所有文件和目录",
	Args:  cobra.ExactArgs(1),
	Run:   runList,
}

var validateCmd = &cobra.Command{
	Use:   "validate [jar文件...]",
	Short: "验证JAR文件",
	Long:  "验证JAR文件的完整性和结构",
	Args:  cobra.MinimumNArgs(1),
	Run:   runValidate,
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(validateCmd)
}

func runList(cmd *cobra.Command, args []string) {
	jarFile := args[0]

	if verbose {
		fmt.Printf("列出JAR文件内容: %s\n", jarFile)
	}

	lister := NewJarLister()
	lister.SetVerbose(verbose)

	if err := lister.ListJarContents(jarFile); err != nil {
		fmt.Fprintf(os.Stderr, "列出文件内容失败: %v\n", err)
		os.Exit(1)
	}
}

func runValidate(cmd *cobra.Command, args []string) {
	if verbose {
		fmt.Printf("验证 %d 个JAR文件...\n", len(args))
	}

	validator := NewJarValidator()
	validator.SetVerbose(verbose)

	allValid := true
	for _, jarFile := range args {
		if err := validator.ValidateJar(jarFile); err != nil {
			fmt.Fprintf(os.Stderr, "验证失败 %s: %v\n", jarFile, err)
			allValid = false
		} else if verbose {
			fmt.Printf("✓ %s 验证通过\n", jarFile)
		}
	}

	if !allValid {
		os.Exit(1)
	}

	fmt.Println("所有JAR文件验证通过")
}
