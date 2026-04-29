package cmd

import (
	"github.com/spf13/cobra"
)

var ingressCmd = &cobra.Command{
	Use:   "ingress <IP>[,<IP>...]",
	Short: "IP 活跃攻击来源情报",
	Long:  "查询 IP 的攻击属性判断，支持逗号分隔批量查询（最多 100 个）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("IpIngressInfo", map[string]interface{}{
			"key": args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(ingressCmd)
}
