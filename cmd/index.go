package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newIndexCmd() *cobra.Command {
	var subjects bool
	var stype, limit, offset int
	cmd := &cobra.Command{
		Use:   "index <目录ID>",
		Short: "查看目录",
		Long:  "查看用户创建的目录（收藏单），--subjects 列出目录条目。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的目录 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client := bgm.NewClient()

			if subjects {
				res, err := client.IndexSubjects(ctx, id, stype, limit, offset)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(res)
				}
				if len(res.Data) == 0 {
					fmt.Println("目录为空")
					return nil
				}
				fmt.Printf("共 %d 条，显示 %d 条:\n\n", res.Total, len(res.Data))
				printIndexSubjects(res.Data)
				return nil
			}

			idx, err := client.Index(ctx, id)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(idx)
			}
			fmt.Printf("ID:     %d\n", idx.ID)
			fmt.Printf("标题:   %s\n", idx.Title)
			fmt.Printf("条目数: %d\n", idx.Total)
			if idx.Creator != nil {
				fmt.Printf("创建者: %s\n", idx.Creator.Username)
			}
			if idx.Stat != nil {
				fmt.Printf("统计:   评论 %d | 收藏 %d\n", idx.Stat.Comments, idx.Stat.Collects)
			}
			if idx.NSFW {
				fmt.Println("NSFW:   true")
			}
			fmt.Printf("创建:   %s\n", idx.CreatedAt)
			fmt.Printf("更新:   %s\n", idx.UpdatedAt)
			if idx.Desc != "" {
				fmt.Printf("\n简介:\n%s\n", idx.Desc)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&subjects, "subjects", false, "列出目录条目")
	cmd.Flags().IntVar(&stype, "type", 0, "条目类型: 1书籍 2动画 3音乐 4游戏 6三次元")
	cmd.Flags().IntVar(&limit, "limit", 20, "返回数量 (1-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	return cmd
}
