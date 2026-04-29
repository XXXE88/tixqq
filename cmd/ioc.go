package cmd

import (
	"github.com/spf13/cobra"
)

var iocCmd = &cobra.Command{
	Use:   "ioc <IP_or_domain>[,<IP_or_domain>...]",
	Short: "IOC 失陷情报批量查询",
	Long:  "查询 IOC（IP 或域名）的失陷情报，逗号分隔批量查询（最多 100 个）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("TiInfo", map[string]interface{}{
			"key": args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(iocCmd)
}
