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

func newCollectCmd() *cobra.Command {
	var remove bool
	cmd := &cobra.Command{
		Use:   "collect <character|person|index> <ID>",
		Short: "收藏角色/人物/目录（需 token）",
		Long:  "收藏指定角色、人物或目录；加 --remove 取消收藏。需要设置 BANGUMI_ACCESS_TOKEN。",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，收藏操作需要登录")
			}
			kind := args[0]
			id, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("无效的 ID: %s", args[1])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			client := bgm.NewClient()

			action := "已收藏"
			if remove {
				action = "已取消收藏"
			}
			switch kind {
			case "character":
				if err := client.CollectCharacter(ctx, id, remove); err != nil {
					return err
				}
				fmt.Printf("%s角色 %d\n", action, id)
			case "person":
				if err := client.CollectPerson(ctx, id, remove); err != nil {
					return err
				}
				fmt.Printf("%s人物 %d\n", action, id)
			case "index":
				if err := client.CollectIndex(ctx, id, remove); err != nil {
					return err
				}
				fmt.Printf("%s目录 %d\n", action, id)
			default:
				return fmt.Errorf("kind 必须是 character|person|index")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&remove, "remove", false, "取消收藏")
	return cmd
}
