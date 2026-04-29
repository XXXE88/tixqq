package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tixqqcli/qxti/pkg"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "配置管理",
	Long:  "管理 tixqq 配置（AppKey 等）。",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化配置",
	Long:  "交互式输入 AppKey，保存到 ~/.tixqq/config.toml。",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print("请输入 AppKey: ")
		reader := bufio.NewReader(os.Stdin)
		appkey, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		appkey = strings.TrimSpace(appkey)
		if appkey == "" {
			return fmt.Errorf("appkey cannot be empty")
		}

		if err := pkg.SaveConfig(appkey); err != nil {
			return err
		}
		fmt.Printf("配置已保存到 ~/.qxti/config.toml\n")
		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "显示当前配置",
	Long:  "显示当前配置信息（AppKey 脱敏显示）。",
	RunE: func(cmd *cobra.Command, args []string) error {
		key, err := pkg.ResolveAppkey("")
		if err != nil {
			fmt.Println("AppKey: 未配置")
			return nil
		}

		// 脱敏显示
		masked := key
		if len(key) > 8 {
			masked = key[:4] + "****" + key[len(key)-4:]
		}
		fmt.Printf("AppKey: %s\n", masked)

		// 显示来源
		if os.Getenv("TIX_APPKEY") != "" {
			fmt.Println("来源: 环境变量 TIX_APPKEY")
		} else {
			fmt.Println("来源: 配置文件 ~/.qxti/config.toml")
		}
		return nil
	},
}

func init() {
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	rootCmd.AddCommand(configCmd)
}
