package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	sandboxTaskID  string
	sandboxMD5     string
	sandboxEnv     string
	sandboxPrivate bool
)

var sandboxCmd = &cobra.Command{
	Use:   "sandbox",
	Short: "文件沙箱分析",
	Long:  "获取沙箱分析报告或上传文件到沙箱进行动态分析。",
}

var sandboxReportCmd = &cobra.Command{
	Use:   "report",
	Short: "获取沙箱分析报告",
	Long:  "通过 task_id 或 md5 获取沙箱分析报告。",
	RunE: func(cmd *cobra.Command, args []string) error {
		if sandboxTaskID == "" && sandboxMD5 == "" {
			return fmt.Errorf("must provide --task-id or --md5")
		}
		params := map[string]string{}
		if sandboxTaskID != "" {
			params["task_id"] = sandboxTaskID
		}
		if sandboxMD5 != "" {
			params["md5"] = sandboxMD5
		}
		if sandboxEnv != "" {
			params["env"] = sandboxEnv
		}
		return uploadAndOutput("FileReport", nil, "", params)
	},
}

var sandboxUploadCmd = &cobra.Command{
	Use:   "upload <file>",
	Short: "上传文件到沙箱",
	Long:  "上传文件到沙箱进行动静态行为分析，返回 task_id 异步查询报告。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if sandboxEnv == "" {
			sandboxEnv = "100"
		}
		params := map[string]string{
			"env": sandboxEnv,
		}
		if sandboxPrivate {
			params["is_private"] = "1"
		} else {
			params["is_private"] = "0"
		}
		return uploadAndOutput("FileUpload", map[string]string{
			"type": "Sandbox",
			"key":  "",
		}, args[0], params)
	},
}

func init() {
	sandboxReportCmd.Flags().StringVar(&sandboxTaskID, "task-id", "", "任务 ID")
	sandboxReportCmd.Flags().StringVar(&sandboxMD5, "md5", "", "文件 MD5")
	sandboxReportCmd.Flags().StringVar(&sandboxEnv, "env", "", "运行环境: 100(Win7)/110(Win10)/120(Linux)")

	sandboxUploadCmd.Flags().StringVar(&sandboxEnv, "env", "100", "运行环境: 100(Win7)/110(Win10)/120(Linux)")
	sandboxUploadCmd.Flags().BoolVar(&sandboxPrivate, "private", false, "样本仅对当前租户可见")

	sandboxCmd.AddCommand(sandboxReportCmd)
	sandboxCmd.AddCommand(sandboxUploadCmd)
	rootCmd.AddCommand(sandboxCmd)
}
