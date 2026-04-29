package cmd

import (
	"github.com/spf13/cobra"
)

var subdomainCmd = &cobra.Command{
	Use:   "subdomain <domain>",
	Short: "子域名查询",
	Long:  "基于 DNS 信息查询域名的子域名列表，最多返回 500 条。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("SubDomainInfo", map[string]interface{}{
			"type": "domain",
			"key":  args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(subdomainCmd)
}
