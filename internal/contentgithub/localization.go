package contentgithub

import (
	"bytes"
	"context"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer/html"
	htmlparse "golang.org/x/net/html"
	"skillmanage/internal/content"
)

func validRepositoryFilePath(value string) bool {
	if value == "" || strings.HasPrefix(value, "/") || strings.ContainsAny(value, "\\\r\n\x00") {
		return false
	}
	for _, part := range strings.Split(value, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// Inspect the already-fetched tree, rather than probing a series of guessed URLs.
// Simplified Chinese comes first, then generic Chinese, then traditional Chinese.
func chineseReadmeRank(value string) int {
	if !validRepositoryFilePath(value) || len(value) > 512 || strings.Count(value, "/") > 2 {
		return -1
	}
	// Only project-level documentation may describe the repository as a whole.
	// A translated README inside a plugin/example/skill belongs to that component.
	directories := strings.Split(strings.ToLower(path.Dir(value)), "/")
	if directories[0] != "." {
		switch directories[0] {
		case "readmes", "docs", "doc", "documentation", "translations", "i18n", "languages", ".github":
		default:
			if len(directories) != 1 || chineseLocaleRank(directories[0]) < 0 {
				return -1
			}
		}
		if len(directories) > 1 && chineseLocaleRank(directories[1]) < 0 {
			return -1
		}
	}
	name := strings.ToLower(path.Base(value))
	if !strings.HasPrefix(name, "readme") || !strings.HasSuffix(name, ".md") {
		return -1
	}
	locale := strings.Trim(strings.TrimSuffix(strings.TrimPrefix(name, "readme"), ".md"), "._-")
	if locale == "" && path.Dir(value) == "." {
		return 3 // The default README may itself be Chinese; inspect it once.
	}
	if locale == "" {
		locale = strings.ToLower(path.Base(path.Dir(value)))
	}
	return chineseLocaleRank(locale)
}

func chineseLocaleRank(locale string) int {
	locale = strings.ReplaceAll(locale, "_", "-")
	switch locale {
	case "zh-cn", "zh-hans", "zh-hans-cn":
		return 0
	case "zh", "cn", "chinese":
		return 1
	case "zh-tw", "zh-hant", "zh-hk", "zh-hant-tw":
		return 2
	}
	return -1
}

func preferredChineseReadme(candidate, current string) bool {
	rank := chineseReadmeRank(candidate)
	if rank < 0 {
		return false
	}
	other := chineseReadmeRank(current)
	if other < 0 || rank != other {
		return other < 0 || rank < other
	}
	if depth, otherDepth := strings.Count(candidate, "/"), strings.Count(current, "/"); depth != otherDepth {
		return depth < otherDepth
	}
	return candidate < current
}

func hasChinese(value string) bool {
	return strings.ContainsFunc(value, func(r rune) bool { return unicode.Is(unicode.Han, r) }) &&
		!strings.ContainsFunc(value, func(r rune) bool {
			return unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
		})
}

func boundedText(value string, limit int) string {
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return value
}

// Markdown and embedded HTML are parsed only for plain text; nothing is mounted
// in a browser, executed, or fetched. Ignore code, navigation, images and scripts.
func chineseMarkdownText(source []byte, tag string, minimumHan, limit int) string {
	if len(source) > maxSkillFileBytes || !utf8.Valid(source) || bytes.ContainsRune(source, 0) {
		return ""
	}
	var rendered bytes.Buffer
	if err := goldmark.New(goldmark.WithRendererOptions(html.WithUnsafe())).Convert(source, &rendered); err != nil {
		return ""
	}
	doc, err := htmlparse.Parse(&rendered)
	if err != nil {
		return ""
	}
	var plain func(*htmlparse.Node, bool) string
	plain = func(node *htmlparse.Node, excludeLinks bool) string {
		if node.Type == htmlparse.ElementNode {
			switch node.Data {
			case "script", "style", "svg", "nav", "pre", "code", "img":
				return ""
			case "a":
				if excludeLinks {
					return ""
				}
			case "br":
				return " "
			}
		}
		if node.Type == htmlparse.TextNode {
			return node.Data
		}
		var text strings.Builder
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			text.WriteString(plain(child, excludeLinks))
		}
		return text.String()
	}
	var find func(*htmlparse.Node) string
	find = func(node *htmlparse.Node) string {
		if node.Type == htmlparse.ElementNode {
			switch node.Data {
			case "script", "style", "svg", "nav", "pre", "code":
				return ""
			}
			if node.Data == tag {
				han := 0
				for _, r := range plain(node, true) {
					if unicode.Is(unicode.Han, r) {
						han++
					}
				}
				if text := plain(node, false); han >= minimumHan && hasChinese(text) {
					return boundedText(strings.Join(strings.Fields(text), " "), limit)
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if value := find(child); value != "" {
				return value
			}
		}
		return ""
	}
	return find(doc)
}

func (c *Collector) localizeProject(ctx context.Context, now time.Time, metadata repositoryMetadata, tree treeEvidence, previous content.Entry, entry *content.Entry) error {
	if entry.Project == nil || tree.ReadmePath == "" {
		return nil
	}
	parts := strings.Split(tree.ReadmePath, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	owner, repo, err := repositoryNameParts(metadata.FullName)
	if err != nil {
		return err
	}
	readmeURL := "https://github.com/" + url.PathEscape(owner) + "/" + url.PathEscape(repo) + "/blob/" + url.PathEscape(metadata.DefaultBranch) + "/" + strings.Join(parts, "/")
	if hasChinese(metadata.Description) {
		entry.Project.SummaryZH, entry.Project.ReadmeZHURL = entry.Summary, readmeURL
		return nil
	}
	if old := previous.Project; old != nil && tree.ReadmeSHA != "" && old.ReadmeSHA == tree.ReadmeSHA {
		entry.Project.ReadmeSHA = tree.ReadmeSHA
		if old.SummaryZH != "" {
			entry.Summary, entry.Project.SummaryZH = old.SummaryZH, old.SummaryZH
			entry.Project.ReadmeZHURL = readmeURL
		}
		return nil
	}
	file, err := c.client.fetchRepositoryFile(ctx, now, metadata.FullName, tree.ReadmePath, metadata.DefaultBranch)
	if err != nil {
		return err // optional failure never suppresses the verified project
	}
	summary := chineseMarkdownText(file.Content, "p", 1, 400)
	// The branch may advance between tree and contents requests. Reuse only a
	// response version that actually matches the tree, never relabel newer bytes.
	if file.SHA == tree.ReadmeSHA {
		entry.Project.ReadmeSHA = file.SHA
	}
	if summary != "" {
		entry.Summary, entry.Project.SummaryZH = summary, summary
		entry.Project.ReadmeZHURL = readmeURL
	}
	return nil
}
