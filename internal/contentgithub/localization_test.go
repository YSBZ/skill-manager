package contentgithub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDiscoveryPrefersAvailableChineseReadmeAndSkillText(t *testing.T) {
	server := newSkillInspectionServer(t, "octo/repo", false, map[string]string{
		"README.md":               "# Demo\n\nEnglish project description.",
		"READMEs/README.zh-TW.md": "# Demo\n\n這是繁體版本的專案介紹。",
		"READMEs/README.zh-CN.md": `<h1>Demo</h1><p><a href="README.md">English</a> | <a href="#">简体中文</a></p><p><strong>将项目代码整理成可搜索的知识图谱。</strong><br>支持多个开发工具。</p><script>ignore()</script>`,
		"skills/review/SKILL.md":  "---\nname: review-helper\ndescription: 帮助检查代码变更并给出改进建议。\n---\n# 代码审阅助手\n",
	})
	defer server.Close()
	store := newCollectorStore()
	c := collectorForFixture(store, server, nil)
	ok, err := c.processCandidate(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
	if err != nil || !ok {
		t.Fatalf("collect: ok=%v err=%v", ok, err)
	}
	entry := store.entries["project_42"]
	if entry.Summary != "将项目代码整理成可搜索的知识图谱。 支持多个开发工具。" {
		t.Fatalf("visible summary = %q", entry.Summary)
	}
	// Assert the actual wire contract, while retaining the original install identity.
	raw, _ := json.Marshal(entry.Project)
	var project map[string]any
	_ = json.Unmarshal(raw, &project)
	if project["readmeZhUrl"] != "https://github.com/octo/repo/blob/main/READMEs/README.zh-CN.md" {
		t.Fatalf("Chinese README source = %v", project["readmeZhUrl"])
	}
	ref := project["skills"].([]any)[0].(map[string]any)
	if ref["displayName"] != "代码审阅助手" || ref["description"] != "帮助检查代码变更并给出改进建议。" || ref["name"] != "review-helper" || ref["verified"] != true {
		t.Fatalf("localized skill and install identity = %+v", ref)
	}
}

func TestChineseReadmeFailureDoesNotHideVerifiedProject(t *testing.T) {
	for _, failure := range []int{http.StatusNotFound, http.StatusServiceUnavailable, http.StatusTooManyRequests} {
		t.Run(http.StatusText(failure), func(t *testing.T) {
			base := newSkillInspectionServer(t, "octo/repo", false, map[string]string{
				"README.zh-CN.md": "# 项目\n\n中文版本的项目介绍。",
				"SKILL.md":        "---\nname: helper\ndescription: English summary\n---\n# Helper\n",
			})
			defer base.Close()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/contents/README.zh-CN.md") {
					w.WriteHeader(failure)
					return
				}
				base.Config.Handler.ServeHTTP(w, r)
			}))
			defer server.Close()
			store := newCollectorStore()
			c := collectorForFixture(store, server, nil)
			ok, _ := c.processCandidate(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
			entry := store.entries["project_42"]
			if !ok || entry.Summary != "MCP server for development testing" || entry.Project == nil || len(entry.Project.Skills) != 1 || !entry.Project.Skills[0].Verified {
				t.Fatalf("optional translation source suppressed verified evidence: %+v", entry)
			}
		})
	}
}

func TestDiscoveryWithoutChineseKeepsEnglishWithOneReadmeRequest(t *testing.T) {
	base := newSkillInspectionServer(t, "octo/repo", false, map[string]string{"README.md": "English only"})
	defer base.Close()
	reads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/contents/") {
			reads++
		}
		base.Config.Handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	store := newCollectorStore()
	c := collectorForFixture(store, server, nil)
	ok, err := c.processCandidate(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
	if err != nil || !ok || store.entries["project_42"].Summary != "MCP server for development testing" || reads != 1 {
		t.Fatalf("English fallback ok=%v err=%v reads=%d", ok, err, reads)
	}
}

func TestDiscoveryFindsChineseInDefaultReadme(t *testing.T) {
	server := newSkillInspectionServer(t, "octo/repo", false, map[string]string{"README.md": "# Demo\n\n这是默认说明文件里的中文项目介绍。"})
	defer server.Close()
	store := newCollectorStore()
	c := collectorForFixture(store, server, nil)
	ok, err := c.processCandidate(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
	if err != nil || !ok || store.entries["project_42"].Summary != "这是默认说明文件里的中文项目介绍。" {
		t.Fatalf("default README Chinese copy missing: entry=%+v err=%v", store.entries["project_42"], err)
	}
}

func TestChineseCopySelectionRespectsProjectScope(t *testing.T) {
	for _, tc := range []struct {
		name, metadata, want string
		files                map[string]string
	}{
		{"ignore plugin translation", "English repository introduction", "English repository introduction", map[string]string{
			"README.md":                    "# Repository\n\nEnglish repository introduction.",
			"plugins/demo/README.zh-CN.md": "# 插件\n\n这是子插件的说明而不是整个项目的介绍。",
		}},
		{"Japanese metadata does not override Chinese", "コードを可視化する開発ツール", "这是项目的官方中文简介。", map[string]string{
			"README.zh-CN.md": "# Demo\n\n这是项目的官方中文简介。",
		}},
		{"short Chinese introduction", "English description", "代码审阅", map[string]string{
			"README.zh-CN.md": "# Demo\n\n代码审阅",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := newSkillInspectionServer(t, "octo/repo", false, tc.files)
			defer base.Close()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/repos/octo/repo" {
					recorder := httptest.NewRecorder()
					base.Config.Handler.ServeHTTP(recorder, r)
					var metadata map[string]any
					_ = json.Unmarshal(recorder.Body.Bytes(), &metadata)
					metadata["description"] = tc.metadata
					_ = json.NewEncoder(w).Encode(metadata)
					return
				}
				base.Config.Handler.ServeHTTP(w, r)
			}))
			defer server.Close()
			store := newCollectorStore()
			c := collectorForFixture(store, server, nil)
			ok, err := c.processCandidate(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
			if err != nil || !ok || store.entries["project_42"].Summary != tc.want {
				t.Fatalf("project summary=%q, want %q; err=%v", store.entries["project_42"].Summary, tc.want, err)
			}
		})
	}
}

func TestSkillLocalizationPreservesLongInstallPath(t *testing.T) {
	longPath := strings.Repeat(strings.Repeat("a", 200)+"/", 3) + "SKILL.md"
	server := newSkillInspectionServer(t, "octo/repo", false, map[string]string{
		longPath: "---\nname: long-path-helper\ndescription: 帮助审阅代码\n---\n# 代码审阅\n",
	})
	defer server.Close()
	client := NewClient(server.URL, nil, "")
	inspection, err := client.inspectRepository(context.Background(), testNow, repositoryCandidate{ID: 42, FullName: "octo/repo"})
	if err != nil || !inspection.Complete || len(inspection.Skills) != 1 || !inspection.Skills[0].Verified || inspection.Skills[0].Path != longPath {
		t.Fatalf("existing long Skill path rejected: %+v, err=%v", inspection, err)
	}
}

func TestSkillDisplayDescriptionIsBoundedWithoutChangingParsedIdentity(t *testing.T) {
	original := strings.Repeat("文", 1024)
	ref, description, err := parseSkillFileDetails(42, "octo/repo", "SKILL.md", []byte("---\nname: helper\ndescription: "+original+"\n---\n# Helper\n"))
	raw, _ := json.Marshal(ref)
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)
	if err != nil || description != original || ref.Name != "helper" || fields["description"] != strings.Repeat("文", 320)+"…" {
		t.Fatalf("display description is unbounded or original metadata changed: %+v, err=%v", ref, err)
	}
}

func TestChineseReadmeCacheUsesOnlyMatchingFileVersion(t *testing.T) {
	for _, tc := range []struct {
		name, contentSHA string
		wantReads        int
	}{
		{"unchanged README reuses Chinese text", "same-tree-version", 1},
		{"branch advanced before contents response", "newer-file-version", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := newSkillInspectionServer(t, "octo/repo", false, map[string]string{"README.zh-CN.md": "# 项目\n\n这是有内容的中文项目简介。"})
			defer base.Close()
			reads := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				recorder := httptest.NewRecorder()
				base.Config.Handler.ServeHTTP(recorder, r)
				if strings.HasSuffix(r.URL.Path, "/git/trees/main") {
					var tree map[string]any
					_ = json.Unmarshal(recorder.Body.Bytes(), &tree)
					for _, item := range tree["tree"].([]any) {
						item.(map[string]any)["sha"] = "same-tree-version"
					}
					_ = json.NewEncoder(w).Encode(tree)
				} else if strings.HasSuffix(r.URL.Path, "/contents/README.zh-CN.md") {
					reads++
					var file map[string]any
					_ = json.Unmarshal(recorder.Body.Bytes(), &file)
					file["sha"] = tc.contentSHA
					_ = json.NewEncoder(w).Encode(file)
				} else {
					w.WriteHeader(recorder.Code)
					_, _ = w.Write(recorder.Body.Bytes())
				}
			}))
			defer server.Close()
			store := newCollectorStore()
			c := collectorForFixture(store, server, nil)
			for _, at := range []time.Time{testNow, testNow.Add(time.Minute)} {
				ok, err := c.processCandidate(context.Background(), at, repositoryCandidate{ID: 42, FullName: "octo/repo"})
				if err != nil || !ok {
					t.Fatalf("collect ok=%v err=%v", ok, err)
				}
			}
			if reads != tc.wantReads || store.entries["project_42"].Summary != "这是有内容的中文项目简介。" {
				t.Fatalf("README reads=%d, want %d; entry=%+v", reads, tc.wantReads, store.entries["project_42"])
			}
		})
	}
}
