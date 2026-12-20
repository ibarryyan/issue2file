package main

import (
	"testing"
	"time"

	"github.com/google/go-github/v57/github"
)

// TestBuildDashboardData_NewDimensions 覆盖新增的类型、关闭原因、账龄、
// 讨论热度、作者构成与分诊健康度指标。
func TestBuildDashboardData_NewDimensions(t *testing.T) {
	now := time.Now()
	recent := now.AddDate(0, 0, -5)
	old := now.AddDate(0, 0, -200)
	closedAt := old.AddDate(0, 0, 10)
	closed2 := old.AddDate(0, 0, 2)

	issues := []*github.Issue{
		{
			Number: github.Int(1), State: github.String("open"), Title: github.String("登录崩溃 panic"),
			Body: github.String("stack trace..."), Comments: github.Int(0),
			CreatedAt: &github.Timestamp{Time: recent}, UpdatedAt: &github.Timestamp{Time: recent},
			User: &github.User{Login: github.String("u1")}, AuthorAssociation: github.String("NONE"),
			Labels: []*github.Label{{Name: github.String("bug")}},
		},
		{
			Number: github.Int(2), State: github.String("closed"), StateReason: github.String("completed"),
			Title: github.String("修复崩溃问题"), Body: github.String("fixed"), Comments: github.Int(3),
			CreatedAt: &github.Timestamp{Time: old}, UpdatedAt: &github.Timestamp{Time: closedAt},
			ClosedAt: &github.Timestamp{Time: closedAt},
			User:     &github.User{Login: github.String("u2")}, AuthorAssociation: github.String("MEMBER"),
			Labels:    []*github.Label{{Name: github.String("bug")}},
			Assignee:  &github.User{Login: github.String("u2")},
			Milestone: &github.Milestone{Title: github.String("v1")},
		},
		{
			Number: github.Int(3), State: github.String("closed"), StateReason: github.String("not_planned"),
			Title: github.String("文档错别字"), Body: github.String("typo"), Comments: github.Int(1),
			CreatedAt: &github.Timestamp{Time: old}, UpdatedAt: &github.Timestamp{Time: old},
			ClosedAt: &github.Timestamp{Time: closed2},
			User:     &github.User{Login: github.String("u3")}, AuthorAssociation: github.String("FIRST_TIME_CONTRIBUTOR"),
			Labels: []*github.Label{{Name: github.String("docs")}},
		},
		{
			Number: github.Int(4), State: github.String("open"), Title: github.String("希望支持导出"),
			Body: github.String("feature request"), Comments: github.Int(5),
			CreatedAt: &github.Timestamp{Time: old}, UpdatedAt: &github.Timestamp{Time: old},
			User: &github.User{Login: github.String("u4")}, AuthorAssociation: github.String("CONTRIBUTOR"),
			Labels: []*github.Label{{Name: github.String("enhancement")}},
		},
	}

	d := BuildDashboardData("o", "r", issues)
	s := d.Summary
	if s.Total != 4 || s.Open != 2 || s.Closed != 2 {
		t.Fatalf("基础计数错误: %+v", s)
	}
	if s.SilentOpen != 1 {
		t.Fatalf("期望零评论未关闭 1 个，实际 %d", s.SilentOpen)
	}
	if s.StaleOpen != 1 {
		t.Fatalf("期望超 90 天无更新 1 个，实际 %d", s.StaleOpen)
	}
	if s.NoAssignee != 3 || s.NoMilestone != 3 || s.NoLabel != 0 {
		t.Fatalf("分诊指标错误: %+v", s)
	}
	if s.AvgComments != 2.3 {
		t.Fatalf("期望平均评论 2.3，实际 %v", s.AvgComments)
	}

	mustFind := func(name string, items []NameValue, want int) {
		t.Helper()
		for _, it := range items {
			if it.Name == name {
				if it.Value != want {
					t.Fatalf("%s 期望 %d，实际 %d", name, want, it.Value)
				}
				return
			}
		}
		t.Fatalf("分布缺少 %q: %v", name, items)
	}

	mustFind(catBug, d.CategoryDist, 2)
	mustFind(catFeature, d.CategoryDist, 1)
	mustFind(catDocs, d.CategoryDist, 1)
	mustFind("已完成", d.CloseReasonDist, 1)
	mustFind("不计划处理", d.CloseReasonDist, 1)
	mustFind("30 天内", d.OpenAgeDist, 1)
	mustFind("181-365 天", d.OpenAgeDist, 1)
	mustFind("0 条", d.CommentsDist, 1)
	mustFind("1-2 条", d.CommentsDist, 1)
	mustFind("3-5 条", d.CommentsDist, 2)
	mustFind("维护者", d.AuthorRoleDist, 1)
	mustFind("贡献者", d.AuthorRoleDist, 1)
	mustFind("首次贡献者", d.AuthorRoleDist, 1)
	mustFind("社区用户", d.AuthorRoleDist, 1)

	// 单条视图字段：闲置天数与作者身份
	for _, v := range d.Issues {
		if v.Number == 4 {
			if v.IdleDays == nil || *v.IdleDays < 199 || *v.IdleDays > 201 {
				t.Fatalf("期望 #4 闲置约 200 天，实际 %v", v.IdleDays)
			}
			if v.Category != catFeature {
				t.Fatalf("期望 #4 分类为需求，实际 %s", v.Category)
			}
		}
		if v.Number == 2 && (v.StateReason != "completed" || !v.HasAssignee || !v.HasMilestone) {
			t.Fatalf("#2 视图字段错误: %+v", v)
		}
	}

	// 报告需覆盖新增维度章节
	report := BuildOverviewReport(d, repoInfo{FullName: "o/r"})
	for _, want := range []string{"关闭原因分布", "问题类型分布", "未关闭 issue 账龄结构", "讨论热度分布", "作者构成", "无指派人 issue"} {
		if !contains(report, want) {
			t.Fatalf("报告缺少新增维度 %q", want)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestBucketHelpers(t *testing.T) {
	if got := commentsBucket(0); got != "0 条" {
		t.Fatalf("commentsBucket(0)=%s", got)
	}
	if got := commentsBucket(11); got != "10 条以上" {
		t.Fatalf("commentsBucket(11)=%s", got)
	}
	if got := openAgeBucket(400); got != "超过 365 天" {
		t.Fatalf("openAgeBucket(400)=%s", got)
	}
	if got := closeReasonOf("open", "reopened"); got != "重新打开" {
		t.Fatalf("closeReasonOf(open,reopened)=%s", got)
	}
	if got := closeReasonOf("closed", ""); got != "未标注" {
		t.Fatalf("closeReasonOf(closed,'')=%s", got)
	}
	if got := authorRole("owner"); got != "维护者" {
		t.Fatalf("authorRole(owner)=%s", got)
	}
}

func TestFirstResponseHours(t *testing.T) {
	created := time.Now().Add(-48 * time.Hour)
	issue := &github.Issue{User: &github.User{Login: github.String("author")}}

	if got := firstResponseHours(issue, nil, created); got != nil {
		t.Fatalf("无评论应返回 nil，实际 %v", *got)
	}
	self := &github.IssueComment{
		CreatedAt: &github.Timestamp{Time: created.Add(1 * time.Hour)},
		User:      &github.User{Login: github.String("author")},
	}
	other := &github.IssueComment{
		CreatedAt: &github.Timestamp{Time: created.Add(6 * time.Hour)},
		User:      &github.User{Login: github.String("maintainer")},
	}
	got := firstResponseHours(issue, []*github.IssueComment{self, other}, created)
	if got == nil || *got != 6 {
		t.Fatalf("应跳过作者自评，期望 6 小时，实际 %v", got)
	}
	got = firstResponseHours(issue, []*github.IssueComment{self}, created)
	if got == nil || *got != 1 {
		t.Fatalf("仅有作者自评时应回退到最早一条，期望 1 小时，实际 %v", got)
	}
}
