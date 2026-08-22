package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"bgm/internal/bgm"
)

// writeJSON 输出带缩进的 JSON。
func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// subjectTypeName 条目类型名。
func subjectTypeName(t int) string {
	switch t {
	case 1:
		return "书籍"
	case 2:
		return "动画"
	case 3:
		return "音乐"
	case 4:
		return "游戏"
	case 6:
		return "三次元"
	default:
		return fmt.Sprintf("类型%d", t)
	}
}

// printSubjects 以表格输出条目列表。
func printSubjects(subs []bgm.Subject) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t名称\t日期\t评分")
	for _, s := range subs {
		name := s.NameCN
		if name == "" {
			name = s.Name
		}
		score := "-"
		if sc := subjectScore(&s); sc > 0 {
			score = fmt.Sprintf("%.2f", sc)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", s.ID, subjectTypeName(s.Type), name, s.Date, score)
	}
	w.Flush()
}

// subjectScore 从 rating 读取评分（搜索/详情接口的评分都放在 rating 里）。
func subjectScore(s *bgm.Subject) float64 {
	if s.Rating != nil {
		return s.Rating.Score
	}
	return 0
}

// subjectRank 从 rating 读取排名。
func subjectRank(s *bgm.Subject) int {
	if s.Rating != nil {
		return s.Rating.Rank
	}
	return 0
}

// printEpisodes 以表格输出章节列表。
func printEpisodes(eps []bgm.Episode) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t集数\t名称\t放送日\t时长")
	for _, e := range eps {
		name := e.NameCN
		if name == "" {
			name = e.Name
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", e.ID, epSort(e), name, e.Airdate, e.Duration)
	}
	w.Flush()
}

// epSort 章节类型与集数的显示。
func epSort(e bgm.Episode) string {
	switch e.Type {
	case 0:
		if e.Sort > 0 {
			return fmt.Sprintf("第%d话", e.Sort)
		}
		return fmt.Sprintf("EP%d", e.Ep)
	case 1:
		return "特别篇"
	case 2:
		return "OP"
	case 3:
		return "ED"
	default:
		return fmt.Sprintf("类型%d", e.Type)
	}
}

// printCharacters 以表格输出角色列表（搜索/收藏通用）。
func printCharacters(chars []bgm.Character) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t类型")
	for _, c := range chars {
		fmt.Fprintf(w, "%d\t%s\t%s\n", c.ID, c.Name, characterTypeName(c.Type))
	}
	w.Flush()
}

// characterTypeName 角色类型名。
func characterTypeName(t int) string {
	switch t {
	case 1:
		return "角色"
	case 2:
		return "机体"
	case 3:
		return "组织"
	case 4:
		return "种族"
	default:
		return fmt.Sprintf("类型%d", t)
	}
}

// printPersons 以表格输出人物列表。
func printPersons(persons []bgm.Person) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t职业")
	for _, p := range persons {
		career := ""
		if len(p.Career) > 0 {
			career = joinStrings(p.Career)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\n", p.ID, p.Name, career)
	}
	w.Flush()
}

// joinStrings 拼接字符串切片。
func joinStrings(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

// printRelatedPersons 条目参与人物列表。
func printRelatedPersons(ps []bgm.RelatedPerson) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t职位\t名称\t参与集数")
	for _, p := range ps {
		career := ""
		if len(p.Career) > 0 {
			career = joinStrings(p.Career)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", p.ID, p.Relation, p.Name, career, p.Eps)
	}
	w.Flush()
}

// printRelatedCharacters 条目角色列表。
func printRelatedCharacters(cs []bgm.RelatedCharacter) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t名称\t声优")
	for _, c := range cs {
		actors := ""
		if len(c.Actors) > 0 {
			names := make([]string, 0, len(c.Actors))
			for _, a := range c.Actors {
				names = append(names, a.Name)
			}
			actors = joinStrings(names)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", c.ID, characterTypeName(c.Type), c.Name, actors)
	}
	w.Flush()
}

// printRelatedSubjects 条目关联条目列表。
func printRelatedSubjects(ss []bgm.RelatedSubject) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t关系\t名称")
	for _, s := range ss {
		name := s.NameCN
		if name == "" {
			name = s.Name
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", s.ID, subjectTypeName(s.Type), s.Relation, name)
	}
	w.Flush()
}

// printRelationSubjects 角色/人物相关条目列表。
func printRelationSubjects(ss []bgm.RelationSubject) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t名称\t职务")
	for _, s := range ss {
		name := s.NameCN
		if name == "" {
			name = s.Name
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", s.ID, subjectTypeName(s.Type), name, s.Staff)
	}
	w.Flush()
}

// printCharacterPersons 角色相关人物（声优）列表。
func printCharacterPersons(ps []bgm.CharacterPerson) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t出演条目\t职务")
	for _, p := range ps {
		subj := p.SubjectNameCN
		if subj == "" {
			subj = p.SubjectName
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", p.ID, p.Name, subj, p.Staff)
	}
	w.Flush()
}

// printPersonCharacters 人物相关角色列表。
func printPersonCharacters(cs []bgm.PersonCharacter) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t所属条目\t职务")
	for _, c := range cs {
		subj := c.SubjectNameCN
		if subj == "" {
			subj = c.SubjectName
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", c.ID, c.Name, subj, c.Staff)
	}
	w.Flush()
}

// printUserCollections 用户条目收藏列表。
func printUserCollections(cs []bgm.UserSubjectCollection) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t收藏\t评分\t名称")
	for _, c := range cs {
		name := ""
		if c.Subject != nil {
			name = c.Subject.NameCN
			if name == "" {
				name = c.Subject.Name
			}
		}
		rate := "-"
		if c.Rate > 0 {
			rate = fmt.Sprintf("%d", c.Rate)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", c.SubjectID, subjectTypeName(c.SubjectType), collectionTypeName(c.Type), rate, name)
	}
	w.Flush()
}

// collectionTypeName 收藏类型名。
func collectionTypeName(t int) string {
	switch t {
	case 1:
		return "想看"
	case 2:
		return "看过"
	case 3:
		return "在看"
	case 4:
		return "搁置"
	case 5:
		return "抛弃"
	default:
		return fmt.Sprintf("类型%d", t)
	}
}

// printUserCharacterCollections 用户角色收藏列表。
func printUserCharacterCollections(cs []bgm.UserCharacterCollection) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t收藏时间")
	for _, c := range cs {
		fmt.Fprintf(w, "%d\t%s\t%s\n", c.ID, c.Name, c.CreatedAt)
	}
	w.Flush()
}

// printUserPersonCollections 用户人物收藏列表。
func printUserPersonCollections(cs []bgm.UserPersonCollection) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t名称\t职业\t收藏时间")
	for _, c := range cs {
		career := ""
		if len(c.Career) > 0 {
			career = joinStrings(c.Career)
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", c.ID, c.Name, career, c.CreatedAt)
	}
	w.Flush()
}

// printIndexSubjects 目录条目列表。
func printIndexSubjects(ss []bgm.IndexSubject) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t类型\t名称\t日期\t备注")
	for _, s := range ss {
		name := s.NameCN
		if name == "" {
			name = s.Name
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", s.ID, subjectTypeName(s.Type), name, s.Date, s.Comment)
	}
	w.Flush()
}

// printRevisions 编辑记录列表。
func printRevisions(rs []bgm.Revision) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\t用户\t时间\t说明")
	for _, r := range rs {
		who := ""
		if r.Creator != nil {
			who = r.Creator.Username
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", r.ID, who, r.CreatedAt, r.Summary)
	}
	w.Flush()
}
