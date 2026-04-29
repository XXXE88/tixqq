package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tixqqcli/qxti/pkg"
)

var (
	appkeyFlag string
	prettyFlag bool
	client     *pkg.Client
)

var rootCmd = &cobra.Command{
	Use:   "qxti",
	Short: "腾讯安全威胁情报 CLI 工具",
	Long:  "qxti — 基于腾讯安全威胁情报 API (xti.qq.com) 的命令行查询工具",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		key, err := pkg.ResolveAppkey(appkeyFlag)
		if err != nil {
			return err
		}
		client = pkg.NewClient(key)
		return nil
	},
	SilenceUsage: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&appkeyFlag, "appkey", "", "API AppKey (default: $TIX_APPKEY or ~/.qxti/config.toml)")
	rootCmd.PersistentFlags().BoolVar(&prettyFlag, "pretty", false, "美化 JSON 输出")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func outputResponse(resp *pkg.APIResponse) {
	if prettyFlag {
		var out map[string]interface{}
		if err := json.Unmarshal(resp.Raw, &out); err == nil {
			data, _ := json.MarshalIndent(out, "", "  ")
			fmt.Println(string(data))
			return
		}
	}
	fmt.Println(string(resp.Raw))
}

func queryAndOutput(action string, params map[string]interface{}) error {
	resp, err := client.Query(context.Background(), action, params)
	if err != nil {
		return err
	}
	outputResponse(resp)
	return nil
}

func uploadAndOutput(action string, fields map[string]string, filePath string, queryParams map[string]string) error {
	resp, err := client.Upload(context.Background(), action, fields, filePath, queryParams)
	if err != nil {
		return err
	}
	outputResponse(resp)
	return nil
}
