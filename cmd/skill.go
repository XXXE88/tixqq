package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	skillURL       string
	skillMD5       string
	skillQueryKey  string
	skillSourceLink string
	skillName      string
	skillPage      int
	skillPageSize  int
)

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Skill 安全分析",
	Long:  "Skill 文件上传检测和分析结果查询。",
}

var skillUploadCmd = &cobra.Command{
	Use:   "upload [file]",
	Short: "Skill 文件上传检测",
	Long:  "上传 Skill 文件或通过 MD5+下载链接提交检测。本地上传: tixqq skill upload <file>；远程拉取: tixqq skill upload --url <link> --md5 <hash>",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			// 本地上传模式
			return uploadAndOutput("SkillAnalysisUpload", map[string]string{}, args[0], nil)
		}
		if skillURL != "" && skillMD5 != "" {
			// 远程拉取模式（无文件，通过 multipart 字段传递）
			return uploadAndOutput("SkillAnalysisUpload", map[string]string{
				"file_md5":         skillMD5,
				"file_download_url": skillURL,
			}, "", nil)
		}
		return fmt.Errorf("provide a file path, or --url and --md5 for remote fetch")
	},
}

var skillQueryCmd = &cobra.Command{
	Use:   "query",
	Short: "Skill 分析结果查询",
	Long:  "通过 MD5/SHA256、source_link 或 skill_name 查询 Skill 安全分析结果。",
	RunE: func(cmd *cobra.Command, args []string) error {
		params := map[string]interface{}{}
		if skillQueryKey != "" {
			params["key"] = skillQueryKey
		}
		if skillSourceLink != "" {
			params["source_link"] = skillSourceLink
		}
		if skillName != "" {
			params["skill_name"] = skillName
		}
		if skillPage > 0 {
			params["page"] = skillPage
		}
		if skillPageSize > 0 {
			params["page_size"] = skillPageSize
		}
		if skillQueryKey == "" && skillSourceLink == "" && skillName == "" {
			return fmt.Errorf("must provide --key, --source-link, or --skill-name")
		}
		return queryAndOutput("SkillAnalysisInfo", params)
	},
}

func init() {
	skillUploadCmd.Flags().StringVar(&skillURL, "url", "", "Skill 文件下载链接")
	skillUploadCmd.Flags().StringVar(&skillMD5, "md5", "", "文件 MD5（与 --url 配合使用）")

	skillQueryCmd.Flags().StringVar(&skillQueryKey, "key", "", "MD5 或 SHA256（逗号分隔批量）")
	skillQueryCmd.Flags().StringVar(&skillSourceLink, "source-link", "", "Skill 分发来源 URL")
	skillQueryCmd.Flags().StringVar(&skillName, "skill-name", "", "Skill 名称")
	skillQueryCmd.Flags().IntVar(&skillPage, "page", 0, "页码（从 1 开始）")
	skillQueryCmd.Flags().IntVar(&skillPageSize, "page-size", 0, "每页条数")

	skillCmd.AddCommand(skillUploadCmd)
	skillCmd.AddCommand(skillQueryCmd)
	rootCmd.AddCommand(skillCmd)
}
