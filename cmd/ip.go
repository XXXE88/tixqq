package cmd

import (
	"github.com/spf13/cobra"
)

var ipCmd = &cobra.Command{
	Use:   "ip <IP>",
	Short: "IP 分析情报查询",
	Long:  "查询 IP 的威胁情报，包括黑白判定、威胁等级、标签、地理位置等。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("IPAnalysis", map[string]interface{}{
			"type": "ip",
			"key":  args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(ipCmd)
}
