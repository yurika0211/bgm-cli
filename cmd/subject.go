package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newSubjectCmd() *cobra.Command {
	var persons, characters, relations bool
	var image, imageURL string
	cmd := &cobra.Command{
		Use:   "subject <条目ID>",
		Short: "查看条目详情",
		Long:  "查看条目的名称、类型、评分、收藏、标签与简介。\n可用 --persons/--characters/--relations 查看关联数据，--image 下载封面。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的条目 ID: %s", args[0])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client := bgm.NewClient()

			if image != "" {
				u, err := client.SubjectImageURL(ctx, id, "large")
				if err != nil {
					return err
				}
				if u == "" {
					return fmt.Errorf("该封面没有图片")
				}
				if err := client.DownloadImage(ctx, u, image); err != nil {
					return err
				}
				fmt.Printf("已保存封面: %s\n", image)
				return nil
			}
			if imageURL != "" {
				u, err := client.SubjectImageURL(ctx, id, imageURL)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(map[string]string{"url": u})
				}
				fmt.Printf("封面: %s\n", u)
				return nil
			}
			if persons {
				ps, err := client.SubjectPersons(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(ps)
				}
				if len(ps) == 0 {
					fmt.Println("没有参与人物")
					return nil
				}
				fmt.Printf("参与人物 %d 人:\n\n", len(ps))
				printRelatedPersons(ps)
				return nil
			}
			if characters {
				cs, err := client.SubjectCharacters(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(cs)
				}
				if len(cs) == 0 {
					fmt.Println("没有角色")
					return nil
				}
				fmt.Printf("角色 %d 人:\n\n", len(cs))
				printRelatedCharacters(cs)
				return nil
			}
			if relations {
				ss, err := client.SubjectRelations(ctx, id)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(ss)
				}
				if len(ss) == 0 {
					fmt.Println("没有关联条目")
					return nil
				}
				fmt.Printf("关联条目 %d 个:\n\n", len(ss))
				printRelatedSubjects(ss)
				return nil
			}

			s, err := client.Subject(ctx, id)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(s)
			}
			printSubjectDetail(s)
			return nil
		},
	}
	cmd.Flags().BoolVar(&persons, "persons", false, "列出参与人物")
	cmd.Flags().BoolVar(&characters, "characters", false, "列出角色")
	cmd.Flags().BoolVar(&relations, "relations", false, "列出关联条目")
	cmd.Flags().StringVar(&image, "image", "", "下载封面到指定文件")
	cmd.Flags().StringVar(&imageURL, "image-url", "large", "打印封面 URL（类型: small/grid/large/medium/common）")
	return cmd
}

func printSubjectDetail(s *bgm.Subject) {
	name := s.NameCN
	if name == "" {
		name = s.Name
	}
	fmt.Printf("ID:   %d\n", s.ID)
	fmt.Printf("名称: %s (%s)\n", name, s.Name)
	fmt.Printf("类型: %s\n", subjectTypeName(s.Type))
	if s.Platform != "" {
		fmt.Printf("平台: %s\n", s.Platform)
	}
	if s.Date != "" {
		fmt.Printf("日期: %s\n", s.Date)
	}
	if rank := subjectRank(s); rank > 0 {
		fmt.Printf("排名: #%d\n", rank)
	}
	if sc := subjectScore(s); sc > 0 {
		total := 0
		if s.Rating != nil {
			total = s.Rating.Total
		}
		fmt.Printf("评分: %.2f (共 %d 人)\n", sc, total)
	}
	if s.Eps > 0 || s.TotalEpisodes > 0 {
		fmt.Printf("章节: %d/%d\n", s.Eps, s.TotalEpisodes)
	}
	if s.Collection != nil {
		c := s.Collection
		fmt.Printf("收藏: 想看 %d | 看过 %d | 在看 %d | 搁置 %d | 抛弃 %d\n",
			c.Wish, c.Collect, c.Doing, c.OnHold, c.Dropped)
	}
	if len(s.Tags) > 0 {
		fmt.Print("标签: ")
		for i, t := range s.Tags {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("%s(%d)", t.Name, t.Count)
		}
		fmt.Println()
	}
	if s.Summary != "" {
		fmt.Printf("\n简介:\n%s\n", s.Summary)
	}
}
