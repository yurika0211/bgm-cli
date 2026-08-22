package cmd

import (
	"context"
	"fmt"
	"os"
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
		Long:  "查看用户创建的目录（收藏单），--subjects 列出目录条目。\n管理操作: index create/edit/add/update/remove。",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，目录写操作需要登录")
			}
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
			printIndex(idx)
			return nil
		},
	}
	cmd.Flags().BoolVar(&subjects, "subjects", false, "列出目录条目")
	cmd.Flags().IntVar(&stype, "type", 0, "条目类型: 1书籍 2动画 3音乐 4游戏 6三次元")
	cmd.Flags().IntVar(&limit, "limit", 20, "返回数量 (1-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	cmd.AddCommand(newIndexCreateCmd(), newIndexEditCmd(), newIndexAddCmd(), newIndexUpdateCmd(), newIndexRemoveCmd())
	return cmd
}

func printIndex(idx *bgm.Index) {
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
}

// newIndexCreateCmd 创建目录: index create --title 标题 [--desc 简介]
func newIndexCreateCmd() *cobra.Command {
	var title, desc string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "创建目录（需 token）",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，目录写操作需要登录")
			}
			if title == "" {
				return fmt.Errorf("--title 不能为空")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			idx, err := bgm.NewClient().CreateIndex(ctx, title, desc)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(idx)
			}
			fmt.Printf("已创建目录 %d: %s\n", idx.ID, idx.Title)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "目录标题")
	cmd.Flags().StringVar(&desc, "desc", "", "目录简介")
	return cmd
}

// newIndexEditCmd 编辑目录: index edit <ID> [--title 标题] [--desc 简介]
func newIndexEditCmd() *cobra.Command {
	var title, desc string
	cmd := &cobra.Command{
		Use:   "edit <目录ID>",
		Short: "编辑目录信息（需 token）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，目录写操作需要登录")
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的目录 ID: %s", args[0])
			}
			if title == "" && desc == "" {
				return fmt.Errorf("至少提供 --title 或 --desc 之一")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			idx, err := bgm.NewClient().UpdateIndex(ctx, id, title, desc)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(idx)
			}
			fmt.Printf("已更新目录 %d: %s\n", idx.ID, idx.Title)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "新标题")
	cmd.Flags().StringVar(&desc, "desc", "", "新简介")
	return cmd
}

// newIndexAddCmd 添加条目: index add <目录ID> --subject 条目ID [--sort N] [--comment 备注]
func newIndexAddCmd() *cobra.Command {
	var subjectID, sort int
	var comment string
	cmd := &cobra.Command{
		Use:   "add <目录ID>",
		Short: "向目录添加条目（需 token）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，目录写操作需要登录")
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的目录 ID: %s", args[0])
			}
			if subjectID <= 0 {
				return fmt.Errorf("--subject 不能为空")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := bgm.NewClient().IndexAddSubject(ctx, id, subjectID, sort, comment); err != nil {
				return err
			}
			fmt.Printf("已将条目 %d 添加到目录 %d\n", subjectID, id)
			return nil
		},
	}
	cmd.Flags().IntVar(&subjectID, "subject", 0, "要添加的条目 ID")
	cmd.Flags().IntVar(&sort, "sort", 0, "排序条件，越小越靠前")
	cmd.Flags().StringVar(&comment, "comment", "", "备注")
	return cmd
}

// newIndexUpdateCmd 修改目录条目: index update <目录ID> --subject 条目ID [--sort N] [--comment 备注]
func newIndexUpdateCmd() *cobra.Command {
	var subjectID, sort int
	var comment string
	cmd := &cobra.Command{
		Use:   "update <目录ID>",
		Short: "修改目录中的条目信息（需 token）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，目录写操作需要登录")
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的目录 ID: %s", args[0])
			}
			if subjectID <= 0 {
				return fmt.Errorf("--subject 不能为空")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := bgm.NewClient().IndexUpdateSubject(ctx, id, subjectID, sort, comment); err != nil {
				return err
			}
			fmt.Printf("已更新目录 %d 中的条目 %d\n", id, subjectID)
			return nil
		},
	}
	cmd.Flags().IntVar(&subjectID, "subject", 0, "目录中的条目 ID")
	cmd.Flags().IntVar(&sort, "sort", 0, "排序条件，越小越靠前")
	cmd.Flags().StringVar(&comment, "comment", "", "备注")
	return cmd
}

// newIndexRemoveCmd 移除目录条目: index remove <目录ID> --subject 条目ID
func newIndexRemoveCmd() *cobra.Command {
	var subjectID int
	cmd := &cobra.Command{
		Use:   "remove <目录ID>",
		Short: "从目录移除条目（需 token）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("无效的目录 ID: %s", args[0])
			}
			if subjectID <= 0 {
				return fmt.Errorf("--subject 不能为空")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := bgm.NewClient().IndexRemoveSubject(ctx, id, subjectID); err != nil {
				return err
			}
			fmt.Printf("已从目录 %d 移除条目 %d\n", id, subjectID)
			return nil
		},
	}
	cmd.Flags().IntVar(&subjectID, "subject", 0, "要移除的条目 ID")
	return cmd
}
