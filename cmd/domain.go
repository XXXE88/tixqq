package cmd

import (
	"github.com/spf13/cobra"
)

var domainCmd = &cobra.Command{
	Use:   "domain <domain>",
	Short: "域名分析情报查询",
	Long:  "查询域名的威胁情报，包括黑白判定、威胁等级、注册信息、DNS 记录等。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("DomainInfo", map[string]interface{}{
			"type": "domain",
			"key":  args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(domainCmd)
}
