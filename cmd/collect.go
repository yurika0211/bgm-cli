package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newCollectCmd() *cobra.Command {
	// 角色/人物/目录收藏
	var remove bool
	// 条目收藏
	var colType, rate, epStatus, volStatus int
	var comment, tags string
	var private bool
	// 章节收藏
	var ids string

	cmd := &cobra.Command{
		Use:   "collect <character|person|index|subject|episode|episodes> <ID>",
		Short: "收藏角色/人物/目录，修改条目与章节收藏（需 token）",
		Long: `收藏指定角色、人物或目录；加 --remove 取消收藏。
subject  修改当前用户条目收藏（--type/--rate/--comment/--tags/--ep-status/--vol-status/--private）
episode  修改当前用户单个章节收藏（--type: 0未收藏 1想看 2看过 3抛弃）
episodes 批量修改章节收藏（<条目ID> --ids 1,2,3 --type N）
需要设置 BANGUMI_ACCESS_TOKEN。`,
		Args: cobra.ExactArgs(2),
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

			switch kind {
			case "character":
				if err := client.CollectCharacter(ctx, id, remove); err != nil {
					return err
				}
				if remove {
					fmt.Printf("已取消收藏角色 %d\n", id)
				} else {
					fmt.Printf("已收藏角色 %d\n", id)
				}
			case "person":
				if err := client.CollectPerson(ctx, id, remove); err != nil {
					return err
				}
				if remove {
					fmt.Printf("已取消收藏人物 %d\n", id)
				} else {
					fmt.Printf("已收藏人物 %d\n", id)
				}
			case "index":
				if err := client.CollectIndex(ctx, id, remove); err != nil {
					return err
				}
				if remove {
					fmt.Printf("已取消收藏目录 %d\n", id)
				} else {
					fmt.Printf("已收藏目录 %d\n", id)
				}
			case "subject":
				if err := collectSubject(ctx, client, id, colType, rate, epStatus, volStatus, comment, tags, private); err != nil {
					return err
				}
			case "episode":
				if err := collectEpisode(ctx, client, id, colType); err != nil {
					return err
				}
			case "episodes":
				if err := collectEpisodes(ctx, client, id, ids, colType); err != nil {
					return err
				}
			default:
				return fmt.Errorf("kind 必须是 character|person|index|subject|episode|episodes")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&remove, "remove", false, "取消收藏（character/person/index）")
	cmd.Flags().IntVar(&colType, "type", 0, "收藏状态: 条目 1想看 2看过 3在看 4搁置 5抛弃；章节 0未收藏 1想看 2看过 3抛弃")
	cmd.Flags().IntVar(&rate, "rate", 0, "评分 (0-10)，0 表示删除评分")
	cmd.Flags().IntVar(&epStatus, "ep-status", 0, "看到章节数（仅书籍条目）")
	cmd.Flags().IntVar(&volStatus, "vol-status", 0, "看到卷数（仅书籍条目）")
	cmd.Flags().StringVar(&comment, "comment", "", "评价")
	cmd.Flags().StringVar(&tags, "tags", "", "标签，逗号分隔")
	cmd.Flags().BoolVar(&private, "private", false, "仅自己可见")
	cmd.Flags().StringVar(&ids, "ids", "", "批量章节 ID，逗号分隔（episodes 使用）")
	return cmd
}

// collectSubject 修改当前用户条目收藏。
func collectSubject(ctx context.Context, client *bgm.Client, subjectID, colType, rate, epStatus, volStatus int, comment, tags string, private bool) error {
	payload := bgm.UserSubjectCollectionModifyPayload{}
	if colType > 0 {
		t := colType
		payload.Type = &t
	}
	if rate > 0 {
		r := rate
		payload.Rate = &r
	}
	if epStatus > 0 {
		e := epStatus
		payload.EpStatus = &e
	}
	if volStatus > 0 {
		v := volStatus
		payload.VolStatus = &v
	}
	if comment != "" {
		c := comment
		payload.Comment = &c
	}
	if private {
		p := true
		payload.Private = &p
	}
	if tags != "" {
		payload.Tags = strings.Split(tags, ",")
		for i := range payload.Tags {
			payload.Tags[i] = strings.TrimSpace(payload.Tags[i])
		}
	}
	if err := client.SetUserCollection(ctx, subjectID, payload); err != nil {
		return err
	}
	fmt.Printf("已修改条目 %d 的收藏\n", subjectID)
	return nil
}

// collectEpisode 修改当前用户单个章节收藏。
func collectEpisode(ctx context.Context, client *bgm.Client, episodeID, colType int) error {
	if colType < 0 || colType > 3 {
		return fmt.Errorf("章节收藏类型必须是 0-3: 0未收藏 1想看 2看过 3抛弃")
	}
	if err := client.UpdateUserEpisodeCollection(ctx, episodeID, colType); err != nil {
		return err
	}
	fmt.Printf("已设置章节 %d 收藏: %s\n", episodeID, episodeCollectionTypeName(colType))
	return nil
}

// collectEpisodes 批量修改当前用户章节收藏。
func collectEpisodes(ctx context.Context, client *bgm.Client, subjectID int, ids string, colType int) error {
	if ids == "" {
		return fmt.Errorf("--ids 不能为空，例如 --ids 1,2,8")
	}
	if colType < 0 || colType > 3 {
		return fmt.Errorf("章节收藏类型必须是 0-3: 0未收藏 1想看 2看过 3抛弃")
	}
	var episodeIDs []int
	for _, part := range strings.Split(ids, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return fmt.Errorf("无效的章节 ID: %s", part)
		}
		episodeIDs = append(episodeIDs, v)
	}
	if err := client.UpdateUserEpisodeCollections(ctx, subjectID, episodeIDs, colType); err != nil {
		return err
	}
	fmt.Printf("已批量设置 %d 个章节的收藏: %s\n", len(episodeIDs), episodeCollectionTypeName(colType))
	return nil
}

func episodeCollectionTypeName(t int) string {
	switch t {
	case 0:
		return "未收藏"
	case 1:
		return "想看"
	case 2:
		return "看过"
	case 3:
		return "抛弃"
	default:
		return fmt.Sprintf("类型%d", t)
	}
}
