package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var flagJSON bool

var rootCmd = &cobra.Command{
	Use:   "bgm",
	Short: "Bangumi CLI - 通过官方 API 查询 Bangumi 数据",
	Long: `bgm 是基于官方 Bangumi API (api.bgm.tv) 的命令行工具。

支持每日放送、条目/角色/人物搜索、条目详情、章节列表等查询。

环境变量:
  BANGUMI_ACCESS_TOKEN  访问令牌，设置后可提升限流配额（约 30 req/min）
  BANGUMI_USER_AGENT    自定义 User-Agent（默认: bgm-cli/0.1.0）
  BANGUMI_BASE_URL      自定义 API 地址（一般不需要）`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute 运行根命令。
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "以 JSON 格式输出")
	rootCmd.AddCommand(
		newCalendarCmd(),
		newSearchCmd(),
		newBrowseCmd(),
		newSubjectCmd(),
		newEpisodeCmd(),
		newEpisodeDetailCmd(),
		newCharacterCmd(),
		newPersonCmd(),
		newUserCmd(),
		newMeCmd(),
		newIndexCmd(),
		newRevisionCmd(),
		newCollectCmd(),
	)
}
