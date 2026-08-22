package cmd

import (
	"context"
	"fmt"
	"sort"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newCalendarCmd() *cobra.Command {
	var day int
	cmd := &cobra.Command{
		Use:   "calendar",
		Short: "查看每日放送",
		Long:  "获取当季在播动画的每日放送表。",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			days, err := bgm.NewClient().Calendar(ctx)
			if err != nil {
				return err
			}
			if flagJSON {
				return writeJSON(days)
			}

			sort.Slice(days, func(i, j int) bool { return days[i].Weekday.ID < days[j].Weekday.ID })

			if day > 0 {
				for _, d := range days {
					if d.Weekday.ID == day {
						printSubjects(d.Items)
						return nil
					}
				}
				return fmt.Errorf("没有星期 %d 的放送数据", day)
			}

			for _, d := range days {
				if len(d.Items) == 0 {
					continue
				}
				fmt.Printf("=== 星期%s ===\n", d.Weekday.CN)
				printSubjects(d.Items)
				fmt.Println()
			}
			return nil
		},
	}
	cmd.Flags().IntVarP(&day, "day", "d", 0, "只看某一天 (1=周一 ... 7=周日)")
	return cmd
}
