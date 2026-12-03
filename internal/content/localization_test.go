package content

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestCatalogDisplaysSimplifiedChineseWithoutChangingOriginals(t *testing.T) {
	ctx := context.Background()
	store := newMemoryCatalogStore()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	entry := testProject("project_42", 42, "owner/繁體工具", now.Format(time.RFC3339), nil)
	entry.DiscoveredAt = now.Format(time.RFC3339)
	store.checkpoints["github"] = testCheckpoint("github", "fresh", now, now.Add(time.Hour))
	entry.Summary = "繁體說明：將程式碼轉為知識圖譜。"
	entry.Project.SummaryZH = entry.Summary
	entry.Project.Skills = []SkillRef{{Name: "understand-code", Path: "繁體/SKILL.md", Repo: "owner/繁體工具", RepositoryID: 42, Verified: true, DisplayName: "程式碼知識圖譜", Description: "整理個人記憶與技能。"}}
	wantOriginal := entry
	wantOriginal.Project = new(Project)
	*wantOriginal.Project = *entry.Project
	wantOriginal.Project.Skills = append([]SkillRef{}, entry.Project.Skills...)
	if err := store.Upsert(ctx, entry); err != nil {
		t.Fatal(err)
	}
	catalog := NewCatalog(store, func() time.Time { return now })
	page, err := catalog.Feed(ctx, Query{Kind: "project", View: "new", Q: "知识图谱"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("simplified search returned %d entries", len(page.Items))
	}
	for _, query := range []string{"知識圖譜", "owner/繁體工具", "understand-code", "个人记忆"} {
		found, err := catalog.Feed(ctx, Query{Kind: "project", View: "new", Q: query})
		if err != nil || len(found.Items) != 1 {
			t.Errorf("search %q returned %d entries, error %v", query, len(found.Items), err)
		}
	}
	detail, err := catalog.Entry(ctx, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, displayed := range []Entry{page.Items[0], detail.Entry} {
		if displayed.Summary != "繁体说明：将程式码转为知识图谱。" || displayed.Project.SummaryZH != displayed.Summary {
			t.Errorf("summary not simplified: %q", displayed.Summary)
		}
		ref := displayed.Project.Skills[0]
		if ref.DisplayName != "程式码知识图谱" || ref.Description != "整理个人记忆与技能。" {
			t.Errorf("skill copy not simplified: %+v", ref)
		}
		if ref.Name != "understand-code" || ref.Path != "繁體/SKILL.md" || ref.Repo != "owner/繁體工具" || ref.RepositoryID != 42 || !ref.Verified {
			t.Errorf("installation identity changed: %+v", ref)
		}
		if displayed.Title != entry.Title {
			t.Errorf("repository name changed: %q", displayed.Title)
		}
	}
	raw, _ := store.Get(ctx, entry.ID)
	if !reflect.DeepEqual(raw, wantOriginal) {
		t.Fatal("presentation mutated original cached entry")
	}
}

func TestCatalogKeepsNonChineseOriginalCopy(t *testing.T) {
	for _, original := range []string{"コードを可視化する開発ツール", "개발 知識 도구", "English project introduction"} {
		t.Run(original, func(t *testing.T) {
			store := newMemoryCatalogStore()
			entry := testProject("project_42", 42, "owner/repo", "2026-12-02T00:00:00Z", nil)
			entry.Summary = original
			entry.Project.Skills = []SkillRef{{Name: "helper", Description: original}}
			if err := store.Upsert(context.Background(), entry); err != nil {
				t.Fatal(err)
			}
			got, err := NewCatalog(store, nil).Entry(context.Background(), entry.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Entry.Summary != original || got.Entry.Project.Skills[0].Description != original {
				t.Fatalf("non-Chinese fallback changed: %+v", got.Entry)
			}
		})
	}
}
