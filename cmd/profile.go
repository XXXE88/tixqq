package cmd

import (
	"github.com/spf13/cobra"
)

var profileCmd = &cobra.Command{
	Use:   "profile <IP>",
	Short: "IP 画像查询",
	Long:  "查询 IP 的网络位置和应用场景画像（VPS/IDC/VPN/CDN/住宅/基站等）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return queryAndOutput("IpProfile", map[string]interface{}{
			"type": "ip",
			"key":  args[0],
		})
	},
}

func init() {
	rootCmd.AddCommand(profileCmd)
}
