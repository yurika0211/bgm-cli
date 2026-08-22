package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newEpisodeCmd() *cobra.Command {
	var etype int
	var limit int
	cmd := &cobra.Command{
		Use:   "episode <条目ID>",
		Short: "查看条目章节列表",
		Long:  "查看条目的章节（话数）列表，可用 --type 过滤：0=本篇 1=特别篇 2=OP 3=ED。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的条目 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			res, err := bgm.NewClient().Episodes(ctx, id, etype, limit, 0)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(res)
			}
			if len(res.Data) == 0 {
				fmt.Println("没有章节数据")
				return nil
			}
			fmt.Printf("共 %d 话，显示 %d 条:\n\n", res.Total, len(res.Data))
			printEpisodes(res.Data)
			return nil
		},
	}
	cmd.Flags().IntVar(&etype, "type", -1, "章节类型: 0=本篇 1=特别篇 2=OP 3=ED")
	cmd.Flags().IntVar(&limit, "limit", 30, "返回数量 (1-100)")
	return cmd
}
