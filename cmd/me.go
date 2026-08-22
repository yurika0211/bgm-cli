package cmd

import (
	"context"
	"fmt"
	"os"

	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newMeCmd() *cobra.Command {
	var episodes bool
	var subjectID, episodeID, epType, limit, offset int
	cmd := &cobra.Command{
		Use:   "me",
		Short: "查看当前登录用户",
		Long: `通过 BANGUMI_ACCESS_TOKEN 获取当前登录用户信息。
--episodes --subject 条目ID  查看自己的章节收藏列表
--episode 章节ID             查看自己单个章节的收藏状态`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，无法获取登录用户")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			client := bgm.NewClient()

			switch {
			case episodeID > 0:
				c, err := client.GetUserEpisodeCollection(ctx, episodeID)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(c)
				}
				printUserEpisodeCollection(c)
				return nil
			case episodes:
				if subjectID <= 0 {
					return fmt.Errorf("--episodes 需要 --subject 条目ID")
				}
				res, err := client.GetUserEpisodeCollections(ctx, subjectID, epType, limit, offset)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(res)
				}
				if len(res.Data) == 0 {
					fmt.Printf("条目 %d 暂无章节收藏\n", subjectID)
					return nil
				}
				fmt.Printf("条目 %d 章节收藏 %d 个，显示 %d 个:\n\n", subjectID, res.Total, len(res.Data))
				for _, c := range res.Data {
					name := ""
					if c.Episode != nil {
						name = c.Episode.NameCN
						if name == "" {
							name = c.Episode.Name
						}
					}
					fmt.Printf("章节 %d\t%s\t%s\n", episodeIDOf(&c), name, episodeCollectionTypeName(c.Type))
				}
				return nil
			default:
				u, err := client.Me(ctx)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(u)
				}
				printUser(u)
				return nil
			}
		},
	}
	cmd.Flags().BoolVar(&episodes, "episodes", false, "查看章节收藏列表")
	cmd.Flags().IntVar(&subjectID, "subject", 0, "条目 ID")
	cmd.Flags().IntVar(&episodeID, "episode", 0, "查看单个章节收藏")
	cmd.Flags().IntVar(&epType, "episode-type", -1, "章节类型: 0本篇 1特别篇 2OP 3ED 4PV 5MAD 6其他")
	cmd.Flags().IntVar(&limit, "limit", 100, "返回数量 (1-1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	return cmd
}

func episodeIDOf(c *bgm.UserEpisodeCollection) int {
	if c.Episode != nil {
		return c.Episode.ID
	}
	return 0
}

func printUserEpisodeCollection(c *bgm.UserEpisodeCollection) {
	id := 0
	name := ""
	if c.Episode != nil {
		id = c.Episode.ID
		name = c.Episode.NameCN
		if name == "" {
			name = c.Episode.Name
		}
	}
	fmt.Printf("章节ID: %d\n", id)
	if name != "" {
		fmt.Printf("名称:   %s\n", name)
	}
	fmt.Printf("收藏:   %s\n", episodeCollectionTypeName(c.Type))
	if c.UpdatedAt > 0 {
		fmt.Printf("更新:   %d\n", c.UpdatedAt)
	} else {
		fmt.Println("更新:   未记录")
	}
	if c.Episode != nil && c.Episode.Airdate != "" {
		fmt.Printf("放送日: %s\n", c.Episode.Airdate)
	}
}
