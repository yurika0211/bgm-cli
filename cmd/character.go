package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newCharacterCmd() *cobra.Command {
	var subjects, persons bool
	var image, imageURL string
	cmd := &cobra.Command{
		Use:   "character <角色ID>",
		Short: "查看角色详情",
		Long:  "查看角色的名称、类型、统计与简介。\n可用 --subjects/--persons 查看关联数据，--image 下载头像。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的角色 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client := bgm.NewClient()

			if image != "" {
				u, err := client.CharacterImageURL(ctx, id, "large")
				if err != nil {
					return err
				}
				if u == "" {
					return fmt.Errorf("该头像没有图片")
				}
				if err := client.DownloadImage(ctx, u, image); err != nil {
					return err
				}
				fmt.Printf("已保存头像: %s\n", image)
				return nil
			}
			if imageURL != "" {
				u, err := client.CharacterImageURL(ctx, id, imageURL)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(map[string]string{"url": u})
				}
				fmt.Printf("头像: %s\n", u)
				return nil
			}
			if subjects {
				ss, err := client.CharacterSubjects(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(ss)
				}
				if len(ss) == 0 {
					fmt.Println("没有相关条目")
					return nil
				}
				fmt.Printf("相关条目 %d 个:\n\n", len(ss))
				printRelationSubjects(ss)
				return nil
			}
			if persons {
				ps, err := client.CharacterPersons(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(ps)
				}
				if len(ps) == 0 {
					fmt.Println("没有相关人物")
					return nil
				}
				fmt.Printf("相关人物 %d 人:\n\n", len(ps))
				printCharacterPersons(ps)
				return nil
			}

			c, err := client.Character(ctx, id)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(c)
			}
			fmt.Printf("ID:   %d\n", c.ID)
			fmt.Printf("名称: %s\n", c.Name)
			fmt.Printf("类型: %s\n", characterTypeName(c.Type))
			if c.Stat != nil {
				fmt.Printf("统计: 评论 %d | 收藏 %d\n", c.Stat.Comments, c.Stat.Collects)
			}
			if c.Summary != "" {
				fmt.Printf("\n简介:\n%s\n", c.Summary)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&subjects, "subjects", false, "列出相关条目")
	cmd.Flags().BoolVar(&persons, "persons", false, "列出相关人物")
	cmd.Flags().StringVar(&image, "image", "", "下载头像到指定文件")
	cmd.Flags().StringVar(&imageURL, "image-url", "large", "打印头像 URL（类型: small/grid/large/medium/common）")
	return cmd
}
