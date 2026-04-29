package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tixqqcli/qxti/pkg"
)

var (
	appkeyFlag string
	jsonFlag   bool
	outputFlag string
	client     *pkg.Client
)

var fieldLabels = map[string]string{
	"result":"判定结果","threat_level":"威胁等级","confidence":"置信度","tags":"威胁标签","basic":"基本信息",
	"campaign":"威胁团伙","context":"关联上下文","family":"威胁家族","first_seen":"首次发现","last_seen":"最近活动",
	"profile":"网络画像","ttps":"ATT&CK 技术","intelligences":"情报来源","port":"恶意端口","scene":"威胁场景",
	"threat_type":"威胁类型","threat_class":"威胁分类","data":"数据","total":"总条数","cursor":"分页游标",
	"vulnerability_detail_list":"漏洞列表","sub_domain_list":"子域名列表","asn":"ASN","isp":"运营商",
	"country":"国家","province":"省份","city":"城市","lat":"纬度","lng":"经度","owner":"归属",
	"name":"名称","desc":"描述","in":"入站","out":"出站","domain":"域名","time":"时间",
	"severity":"风险等级","score":"评分","priority":"修复优先级","category":"漏洞类型",
	"cve_id":"CVE ID","vul_id":"漏洞 ID",
}

var threatLevelText = map[int]string{
	0: "无信息", 1: "无威胁", 2: "低危", 3: "中危", 4: "高危", 5: "严重",
}

var resultText = map[string]string{
	"black": "恶意", "white": "安全", "suspicious": "可疑", "info": "基础信息",
}

func fieldLabel(key string) string {
	if l, ok := fieldLabels[key]; ok {
		return l
	}
	return key
}

func skipField(k string) bool {
	return k == "return_code" || k == "return_msg" || k == "ver"
}

func isEmpty(v interface{}) bool {
	switch val := v.(type) {
	case nil:
		return true
	case string:
		return val == ""
	case []interface{}:
		return len(val) == 0
	case map[string]interface{}:
		for _, sv := range val {
			if !isEmpty(sv) {
				return false
			}
		}
		return true
	}
	return false
}

func formatSlice(items []interface{}, indent string) string {
	var lines []string
	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			parts := []string{}
			for k, v := range m {
				if !isEmpty(v) {
					parts = append(parts, fmt.Sprintf("%s=%v", k, v))
				}
			}
			if len(parts) > 0 {
				sort.Strings(parts)
				lines = append(lines, indent+"  - "+strings.Join(parts, " | "))
			}
		} else if s, ok := item.(string); ok && s != "" {
			lines = append(lines, indent+"  - "+s)
		} else {
			lines = append(lines, fmt.Sprintf("%s  - %v", indent, item))
		}
	}
	return strings.Join(lines, "\n")
}

func formatValue(v interface{}, indent string) string {
	switch val := v.(type) {
	case string:
		if t, ok := resultText[val]; ok {
			return t
		}
		return val
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%.2f", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case nil:
		return "-"
	default:
		return fmt.Sprintf("%v", val)
	}
}

func formatObject(m map[string]interface{}, indent string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var lines []string
	for _, k := range keys {
		if skipField(k) {
			continue
		}
		v := m[k]
		if isEmpty(v) {
			continue
		}

		label := fieldLabel(k)
		switch val := v.(type) {
		case map[string]interface{}:
			if len(val) == 0 {
				continue
			}
			lines = append(lines, indent+label+":")
			lines = append(lines, formatObject(val, indent+"  "))
		case []interface{}:
			if len(val) == 0 {
				continue
			}
			lines = append(lines, indent+label+":")
			lines = append(lines, formatSlice(val, indent))
		case float64:
			if k == "threat_level" {
				level := int(val)
				text := threatLevelText[level]
				if text == "" {
					text = fmt.Sprintf("等级%d", level)
				}
				lines = append(lines, fmt.Sprintf("%s%s: %d (%s)", indent, label, level, text))
			} else if k == "confidence" && val == 0 {
				continue
			} else {
				lines = append(lines, fmt.Sprintf("%s%s: %s", indent, label, formatValue(val, indent)))
			}
		default:
			display := formatValue(val, indent)
			lines = append(lines, fmt.Sprintf("%s%s: %s", indent, label, display))
		}
	}
	return strings.Join(lines, "\n")
}

var rootCmd = &cobra.Command{
	Use:   "qxti",
	Short: "腾讯安全威胁情报 CLI 工具",
	Long:  "qxti — 基于腾讯安全威胁情报 API (xti.qq.com) 的命令行查询工具",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "config" || (cmd.Parent() != nil && cmd.Parent().Name() == "config") {
			return nil
		}
		if cmd.Name() == "completion" || cmd.Name() == "help" {
			return nil
		}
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
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "输出原始 JSON")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", "", "输出到文件 (如 result.json)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func outputResponse(resp *pkg.APIResponse) error {
	if outputFlag != "" {
		return os.WriteFile(outputFlag, resp.Raw, 0644)
	}
	if jsonFlag {
		fmt.Println(string(resp.Raw))
		return nil
	}
	var data interface{}
	if err := json.Unmarshal(resp.Raw, &data); err != nil {
		fmt.Println(string(resp.Raw))
		return nil
	}
	switch v := data.(type) {
	case map[string]interface{}:
		if rc, ok := v["return_code"].(float64); ok && rc != 0 && rc != 1 {
			msg, _ := v["return_msg"].(string)
			fmt.Fprintf(os.Stderr, "Error (%d): %s\n", int(rc), msg)
			return fmt.Errorf("API error: code %d", int(rc))
		}
		fmt.Println(formatObject(v, ""))
	case []interface{}:
		for i, item := range v {
			if i > 0 {
				fmt.Println("---")
			}
			if m, ok := item.(map[string]interface{}); ok {
				fmt.Println(formatObject(m, ""))
			}
		}
	default:
		fmt.Println(formatValue(v, ""))
	}
	return nil
}

func queryAndOutput(action string, params map[string]interface{}) error {
	resp, err := client.Query(context.Background(), action, params)
	if err != nil {
		return err
	}
	return outputResponse(resp)
}

func uploadAndOutput(action string, fields map[string]string, filePath string, queryParams map[string]string) error {
	resp, err := client.Upload(context.Background(), action, fields, filePath, queryParams)
	if err != nil {
		return err
	}
	return outputResponse(resp)
}