package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newEpisodeDetailCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "episode-detail <章节ID>",
		Short: "查看章节详情",
		Long:  "查看单个章节的标题、放送日期、时长与简介。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的章节 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			e, err := bgm.NewClient().EpisodeDetail(ctx, id)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(e)
			}
			name := e.NameCN
			if name == "" {
				name = e.Name
			}
			fmt.Printf("ID:     %d\n", e.ID)
			fmt.Printf("章节:   %s\n", epSort(*e))
			fmt.Printf("标题:   %s\n", name)
			fmt.Printf("所属条目: %d\n", e.SubjectID)
			if e.Airdate != "" {
				fmt.Printf("放送日: %s\n", e.Airdate)
			}
			if e.Duration != "" {
				fmt.Printf("时长:   %s\n", e.Duration)
			}
			if e.Comment > 0 {
				fmt.Printf("评论:   %d\n", e.Comment)
			}
			if e.Desc != "" {
				fmt.Printf("\n简介:\n%s\n", e.Desc)
			}
			return nil
		},
	}
	return cmd
}
