package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newPersonCmd() *cobra.Command {
	var subjects, characters bool
	var image, imageURL string
	cmd := &cobra.Command{
		Use:   "person <人物ID>",
		Short: "查看人物详情",
		Long:  "查看制作人员/声优的名称、职业、统计与简介。\n可用 --subjects/--characters 查看关联数据，--image 下载头像。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的人物 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client := bgm.NewClient()

			if image != "" {
				u, err := client.PersonImageURL(ctx, id, "large")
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
				u, err := client.PersonImageURL(ctx, id, imageURL)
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
				ss, err := client.PersonSubjects(ctx, id)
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
			if characters {
				cs, err := client.PersonCharacters(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(cs)
				}
				if len(cs) == 0 {
					fmt.Println("没有相关角色")
					return nil
				}
				fmt.Printf("相关角色 %d 个:\n\n", len(cs))
				printPersonCharacters(cs)
				return nil
			}

			p, err := client.Person(ctx, id)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(p)
			}
			fmt.Printf("ID:   %d\n", p.ID)
			fmt.Printf("名称: %s\n", p.Name)
			if len(p.Career) > 0 {
				fmt.Printf("职业: %s\n", strings.Join(p.Career, ", "))
			}
			if p.Gender != "" {
				fmt.Printf("性别: %s\n", p.Gender)
			}
			if p.Stat != nil {
				fmt.Printf("统计: 评论 %d | 收藏 %d\n", p.Stat.Comments, p.Stat.Collects)
			}
			if p.Summary != "" {
				fmt.Printf("\n简介:\n%s\n", p.Summary)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&subjects, "subjects", false, "列出相关条目")
	cmd.Flags().BoolVar(&characters, "characters", false, "列出相关角色")
	cmd.Flags().StringVar(&image, "image", "", "下载头像到指定文件")
	cmd.Flags().StringVar(&imageURL, "image-url", "large", "打印头像 URL（类型: small/grid/large/medium/common）")
	return cmd
}
