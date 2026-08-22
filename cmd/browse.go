package cmd

import (
	"context"
	"fmt"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newBrowseCmd() *cobra.Command {
	var stype string
	var cat, platform, sort string
	var series bool
	var year, month, limit, offset int
	cmd := &cobra.Command{
		Use:   "browse",
		Short: "浏览条目列表",
		Long:  "按类型/年份/月份/排序浏览条目（GET /v0/subjects）。--type 必填。",
		RunE: func(cmd *cobra.Command, args []string) error {
			t := parseSubjectType(stype)
			if t == 0 {
				return fmt.Errorf("--type 必填: book|anime|music|game|real")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			res, err := bgm.NewClient().BrowseSubjects(ctx, t, cat, platform, sort, series, year, month, limit, offset)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(res)
			}
			if len(res.Data) == 0 {
				fmt.Println("没有找到结果")
				return nil
			}
			fmt.Printf("共 %d 条，显示 %d 条:\n\n", res.Total, len(res.Data))
			printSubjects(res.Data)
			return nil
		},
	}
	cmd.Flags().StringVar(&stype, "type", "", "条目类型（必填）: book|anime|music|game|real")
	cmd.Flags().StringVar(&cat, "cat", "", "条目分类: 如 tv|ova|movie|web（动画）、novel|comic（书籍）")
	cmd.Flags().StringVar(&platform, "platform", "", "平台（游戏）")
	cmd.Flags().StringVar(&sort, "sort", "", "排序: date|rank")
	cmd.Flags().BoolVar(&series, "series", false, "仅系列（书籍）")
	cmd.Flags().IntVar(&year, "year", 0, "年份")
	cmd.Flags().IntVar(&month, "month", 0, "月份")
	cmd.Flags().IntVar(&limit, "limit", 20, "返回数量 (1-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	return cmd
}
