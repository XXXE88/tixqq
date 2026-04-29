package cmd

import (
	"github.com/spf13/cobra"
)

var (
	fileQueryType string
	fileQueryKey  string
	fileScanApk   bool
)

var fileCmd = &cobra.Command{
	Use:   "file",
	Short: "文件信誉情报",
	Long:  "文件信誉查询与文件上传鉴定。",
}

var fileQueryCmd = &cobra.Command{
	Use:   "query",
	Short: "文件信誉查询",
	Long:  "基于 MD5/SHA1/SHA256 查询文件信誉情报。",
	RunE: func(cmd *cobra.Command, args []string) error {
		if fileQueryType == "" || fileQueryKey == "" {
			return cmd.Help()
		}
		return queryAndOutput("FileInfo", map[string]interface{}{
			"type": fileQueryType,
			"key":  fileQueryKey,
		})
	},
}

var fileScanCmd = &cobra.Command{
	Use:   "scan <file>",
	Short: "文件上传鉴定",
	Long:  "上传文件进行静态分析鉴定（支持通用扫描和 APK 专项扫描）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		scanType := "FileScan"
		if fileScanApk {
			scanType = "ApkFileScan"
		}
		return uploadAndOutput("FileUpload", map[string]string{
			"type": scanType,
			"key":  "",
		}, args[0], nil)
	},
}

func init() {
	fileQueryCmd.Flags().StringVar(&fileQueryType, "type", "", "哈希类型: md5/sha1/sha256")
	fileQueryCmd.Flags().StringVar(&fileQueryKey, "key", "", "哈希值")
	fileScanCmd.Flags().BoolVar(&fileScanApk, "apk", false, "使用 APK 专项扫描")

	fileCmd.AddCommand(fileQueryCmd)
	fileCmd.AddCommand(fileScanCmd)
	rootCmd.AddCommand(fileCmd)
}
