package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newRevisionCmd() *cobra.Command {
	var limit, offset int
	var detail int
	cmd := &cobra.Command{
		Use:   "revision <subject|character|person|episode> <ID>",
		Short: "查看编辑记录",
		Long:  "查看条目的编辑历史；--detail <修订ID> 查看单条修订详情。",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind := args[0]
			switch kind {
			case "subject", "character", "person", "episode":
			default:
				return fmt.Errorf("kind 必须是 subject|character|person|episode")
			}
			id, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("无效的 ID: %s", args[1])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			client := bgm.NewClient()

			if detail > 0 {
				r, err := client.RevisionDetail(ctx, kind, detail)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(r)
				}
				who := ""
				if r.Creator != nil {
					who = r.Creator.Username
				}
				fmt.Printf("修订ID: %d\n", r.ID)
				fmt.Printf("用户:   %s\n", who)
				fmt.Printf("时间:   %s\n", r.CreatedAt)
				if r.Summary != "" {
					fmt.Printf("说明:   %s\n", r.Summary)
				}
				return nil
			}

			res, err := client.Revisions(ctx, kind, id, limit, offset)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(res)
			}
			if len(res.Data) == 0 {
				fmt.Println("没有编辑记录")
				return nil
			}
			fmt.Printf("共 %d 条修订，显示 %d 条（用 --detail <修订ID> 查看详情）:\n\n", res.Total, len(res.Data))
			printRevisions(res.Data)
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "返回数量 (1-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	cmd.Flags().IntVar(&detail, "detail", 0, "查看指定修订ID的详情")
	return cmd
}
