package cmd

import (
	"github.com/spf13/cobra"
)

var (
	vulnKey          string
	vulnPriority     string
	vulnSeverity     string
	vulnSubmitStart  string
	vulnSubmitEnd    string
	vulnUpdateStart  string
	vulnUpdateEnd    string
	vulnCursor       string
)

var vulnCmd = &cobra.Command{
	Use:   "vuln",
	Short: "漏洞情报查询",
	Long:  "基于 CVE/CNVD/CNNVD/组件/描述等维度查询漏洞情报，支持分页。",
	RunE: func(cmd *cobra.Command, args []string) error {
		params := map[string]interface{}{}
		if vulnKey != "" {
			params["key"] = vulnKey
		}
		if vulnPriority != "" {
			params["priority"] = vulnPriority
		}
		if vulnSeverity != "" {
			params["severity"] = vulnSeverity
		}
		if vulnSubmitStart != "" {
			params["submit_time_start"] = vulnSubmitStart
		}
		if vulnSubmitEnd != "" {
			params["submit_time_end"] = vulnSubmitEnd
		}
		if vulnUpdateStart != "" {
			params["update_time_start"] = vulnUpdateStart
		}
		if vulnUpdateEnd != "" {
			params["update_time_end"] = vulnUpdateEnd
		}
		if vulnCursor != "" {
			params["cursor"] = vulnCursor
		}
		return queryAndOutput("VulnInfo", params)
	},
}

func init() {
	vulnCmd.Flags().StringVar(&vulnKey, "key", "", "查询关键字 (CVE ID / 描述 / 标签如 #poc)")
	vulnCmd.Flags().StringVar(&vulnPriority, "priority", "", "修复优先级: P0/P1/P2/P3")
	vulnCmd.Flags().StringVar(&vulnSeverity, "severity", "", "风险等级: low/medium/high/critical/unknown")
	vulnCmd.Flags().StringVar(&vulnSubmitStart, "submit-start", "", "提交时间不早于 (2006-01-02 15:04:05)")
	vulnCmd.Flags().StringVar(&vulnSubmitEnd, "submit-end", "", "提交时间不晚于")
	vulnCmd.Flags().StringVar(&vulnUpdateStart, "update-start", "", "更新时间不早于")
	vulnCmd.Flags().StringVar(&vulnUpdateEnd, "update-end", "", "更新时间不晚于")
	vulnCmd.Flags().StringVar(&vulnCursor, "cursor", "", "分页游标")
	rootCmd.AddCommand(vulnCmd)
}
