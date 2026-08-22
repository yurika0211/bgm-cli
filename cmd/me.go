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
	cmd := &cobra.Command{
		Use:   "me",
		Short: "查看当前登录用户",
		Long:  "通过 BANGUMI_ACCESS_TOKEN 获取当前登录用户信息。",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if os.Getenv("BANGUMI_ACCESS_TOKEN") == "" {
				return fmt.Errorf("未设置 BANGUMI_ACCESS_TOKEN，无法获取登录用户")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			u, err := bgm.NewClient().Me(ctx)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(u)
			}
			printUser(u)
			return nil
		},
	}
	return cmd
}
