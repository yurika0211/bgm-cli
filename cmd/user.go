package cmd

import (
	"context"
	"fmt"
	"time"

	"bgm/internal/bgm"
	"github.com/spf13/cobra"
)

func newUserCmd() *cobra.Command {
	var collections, characters, persons bool
	var collectionID, characterID, personID int
	var subjectType, colType, limit, offset int
	var avatar bool
	var avatarDownload string
	cmd := &cobra.Command{
		Use:   "user <用户名>",
		Short: "查看用户信息与收藏",
		Long:  "查看用户资料、条目收藏、角色收藏与人物收藏。\n示例: bgm user shiokou --collections --subject-type anime",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			client := bgm.NewClient()

			switch {
			case avatar:
				u, err := client.UserAvatarURL(ctx, username, "large")
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(map[string]string{"url": u})
				}
				fmt.Printf("头像: %s\n", u)
				if avatarDownload != "" {
					if err := client.DownloadImage(ctx, u, avatarDownload); err != nil {
						return err
					}
					fmt.Printf("已下载到 %s\n", avatarDownload)
				}
				return nil
			case characterID > 0:
				c, err := client.UserCharacterCollection(ctx, username, characterID)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(c)
				}
				fmt.Printf("角色ID: %d\n", c.ID)
				fmt.Printf("名称:   %s\n", c.Name)
				fmt.Printf("类型:   %s\n", characterTypeName(c.Type))
				fmt.Printf("收藏时间: %s\n", c.CreatedAt)
				return nil
			case personID > 0:
				p, err := client.UserPersonCollection(ctx, username, personID)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(p)
				}
				fmt.Printf("人物ID: %d\n", p.ID)
				fmt.Printf("名称:   %s\n", p.Name)
				fmt.Printf("类型:   %s\n", personTypeName(p.Type))
				if len(p.Career) > 0 {
					fmt.Printf("职业:   %s\n", joinStrings(p.Career))
				}
				fmt.Printf("收藏时间: %s\n", p.CreatedAt)
				return nil
			case collectionID > 0:
				c, err := client.UserCollection(ctx, username, collectionID)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(c)
				}
				printUserCollection(c)
				return nil
			case characters:
				res, err := client.UserCharacterCollections(ctx, username, limit, offset)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(res)
				}
				if len(res.Data) == 0 {
					fmt.Println("没有角色收藏")
					return nil
				}
				fmt.Printf("角色收藏 %d 个，显示 %d 个:\n\n", res.Total, len(res.Data))
				printUserCharacterCollections(res.Data)
				return nil
			case persons:
				res, err := client.UserPersonCollections(ctx, username, limit, offset)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(res)
				}
				if len(res.Data) == 0 {
					fmt.Println("没有人物收藏")
					return nil
				}
				fmt.Printf("人物收藏 %d 个，显示 %d 个:\n\n", res.Total, len(res.Data))
				printUserPersonCollections(res.Data)
				return nil
			case collections:
				res, err := client.UserCollections(ctx, username, subjectType, colType, limit, offset)
				if err != nil {
					return err
				}
				if flagJSON {
					return writeJSON(res)
				}
				if len(res.Data) == 0 {
					fmt.Println("没有条目收藏")
					return nil
				}
				fmt.Printf("条目收藏 %d 个，显示 %d 个:\n\n", res.Total, len(res.Data))
				printUserCollections(res.Data)
				return nil
			default:
				u, err := client.User(ctx, username)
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
	cmd.Flags().BoolVar(&collections, "collections", false, "列出条目收藏")
	cmd.Flags().IntVar(&collectionID, "collection", 0, "查看单个条目的收藏状态")
	cmd.Flags().BoolVar(&characters, "characters", false, "列出角色收藏")
	cmd.Flags().IntVar(&characterID, "character", 0, "查看单个角色的收藏")
	cmd.Flags().BoolVar(&persons, "persons", false, "列出人物收藏")
	cmd.Flags().IntVar(&personID, "person", 0, "查看单个人物的收藏")
	cmd.Flags().BoolVar(&avatar, "avatar", false, "获取头像 URL")
	cmd.Flags().StringVar(&avatarDownload, "avatar-download", "", "下载头像到指定路径")
	cmd.Flags().IntVar(&subjectType, "subject-type", 0, "收藏条目类型: 1书籍 2动画 3音乐 4游戏 6三次元")
	cmd.Flags().IntVar(&colType, "type", 0, "收藏状态: 1想看 2看过 3在看 4搁置 5抛弃")
	cmd.Flags().IntVar(&limit, "limit", 20, "返回数量 (1-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "跳过前 N 条")
	return cmd
}

func personTypeName(t int) string {
	switch t {
	case 1:
		return "个人"
	case 2:
		return "公司"
	case 3:
		return "组合"
	default:
		return fmt.Sprintf("类型%d", t)
	}
}

func printUser(u *bgm.User) {
	fmt.Printf("ID:     %d\n", u.ID)
	fmt.Printf("用户名: %s\n", u.Username)
	if u.Nickname != "" {
		fmt.Printf("昵称:   %s\n", u.Nickname)
	}
	fmt.Printf("用户组: %s\n", userGroupName(u.UserGroup))
	if u.Sign != "" {
		fmt.Printf("签名:   %s\n", u.Sign)
	}
	if u.Avatar.Large != "" {
		fmt.Printf("头像:   %s\n", u.Avatar.Large)
	}
}

func userGroupName(g int) string {
	switch g {
	case 0:
		return "游客"
	case 1:
		return "Bangumi 管理猿"
	case 2:
		return "Bangumi 管理员"
	case 3:
		return "天窗管理猿"
	case 4:
		return "天窗管理员"
	case 10:
		return "维基条目管理猿"
	case 11:
		return "维基条目管理员"
	case 12:
		return "维基条目撰写员"
	case 13:
		return "维基条目编辑员"
	case 14:
		return "维基条目用户"
	case 15:
		return "维基条目用户（限制）"
	default:
		return fmt.Sprintf("组%d", g)
	}
}

func printUserCollection(c *bgm.UserSubjectCollection) {
	name := ""
	if c.Subject != nil {
		name = c.Subject.NameCN
		if name == "" {
			name = c.Subject.Name
		}
	}
	fmt.Printf("条目ID: %d\n", c.SubjectID)
	if name != "" {
		fmt.Printf("名称:   %s\n", name)
	}
	fmt.Printf("收藏:   %s\n", collectionTypeName(c.Type))
	if c.Rate > 0 {
		fmt.Printf("评分:   %d\n", c.Rate)
	}
	if c.EpStatus > 0 {
		fmt.Printf("看到章节: %d\n", c.EpStatus)
	}
	if c.VolStatus > 0 {
		fmt.Printf("看到卷数: %d\n", c.VolStatus)
	}
	if len(c.Tags) > 0 {
		fmt.Printf("标签:   %s\n", joinStrings(c.Tags))
	}
	if c.Comment != "" {
		fmt.Printf("评论:\n%s\n", c.Comment)
	}
	if c.UpdatedAt != "" {
		fmt.Printf("更新:   %s\n", c.UpdatedAt)
	}
}
