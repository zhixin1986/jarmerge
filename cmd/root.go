package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jarmerge",
	Short: "JAR包合并工具",
	Long:  `JAR包合并工具，可以将多个JAR文件合并为一个JAR文件，处理重复文件和依赖关系。`,
}

var mergeCmd = &cobra.Command{
	Use:   "merge [jar文件1] [jar文件2] ...",
	Short: "合并多个JAR包",
	Long: `合并多个JAR包到一个输出JAR文件中。
该命令会解压所有输入的JAR文件，合并内容，并创建一个新的JAR文件。`,
	Args: cobra.MinimumNArgs(2),
	Run:  runMerge,
}

var (
	outputFile   string
	verbose      bool
	overwrite    bool
	excludeFiles []string
)

func init() {
	rootCmd.AddCommand(mergeCmd)

	mergeCmd.Flags().StringVarP(&outputFile, "output", "o", "merged.jar", "输出JAR文件名")
	mergeCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "显示详细信息")
	mergeCmd.Flags().BoolVar(&overwrite, "overwrite", false, "覆盖重复文件（默认跳过）")
	mergeCmd.Flags().StringArrayVar(&excludeFiles, "exclude", []string{}, "排除的文件模式")
}

func Execute() error {
	return rootCmd.Execute()
}

func runMerge(cmd *cobra.Command, args []string) {
	if verbose {
		fmt.Printf("正在合并 %d 个JAR文件...\n", len(args))
		fmt.Printf("输出文件: %s\n", outputFile)
	}

	merger := NewJarMerger()
	merger.SetVerbose(verbose)
	merger.SetOverwrite(overwrite)
	merger.SetExcludePatterns(excludeFiles)

	if err := merger.Merge(args, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "合并失败: %v\n", err)
		os.Exit(1)
	}

	if verbose {
		fmt.Println("JAR文件合并完成!")
	}
}
