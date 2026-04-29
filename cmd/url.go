package cmd

import (
	"github.com/spf13/cobra"
)

var urlCmd = &cobra.Command{
	Use:   "url <URL>",
	Short: "URL 分析情报查询",
	Long:  "查询 URL 的威胁情报，包含黑白判定、风险标签（社工欺诈、黄赌毒等）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("UrlInfo", map[string]interface{}{
			"type": "url",
			"key":  args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(urlCmd)
}
