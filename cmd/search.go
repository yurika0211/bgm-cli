package cmd

import (
	"context"
	"fmt"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newSearchCmd() *cobra.Command {
	var stype string
	var kind string
	var limit int
	cmd := &cobra.Command{
		Use:   "search <关键词>",
		Short: "搜索条目/角色/人物",
		Long:  "按关键词搜索条目（--kind subject，默认）、角色（--kind character）或人物（--kind person）。",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			client := bgm.NewClient()

			switch kind {
			case "character":
				res, err := client.SearchCharacters(ctx, args[0], limit, 0)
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
				printCharacters(res.Data)
				return nil
			case "person":
				res, err := client.SearchPersons(ctx, args[0], limit, 0)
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
				printPersons(res.Data)
				return nil
			default:
				res, err := client.SearchSubjects(ctx, args[0], parseSubjectType(stype), limit, 0)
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
			}
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "subject", "搜索类型: subject|character|person")
	cmd.Flags().StringVar(&stype, "type", "", "条目类型: book|anime|music|game|real（仅 subject）")
	cmd.Flags().IntVar(&limit, "limit", 10, "返回数量 (1-100)")
	return cmd
}

// parseSubjectType 把类型名转成 API 的数字。
func parseSubjectType(s string) int {
	switch s {
	case "book":
		return 1
	case "anime":
		return 2
	case "music":
		return 3
	case "game":
		return 4
	case "real":
		return 6
	default:
		return 0
	}
}
