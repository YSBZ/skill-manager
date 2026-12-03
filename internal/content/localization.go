package content

import (
	"strings"
	"sync"
	"unicode"

	"github.com/go-ego/gocc"
)

var simplifiedConverter = sync.OnceValues(func() (*gocc.Converter, error) {
	// The converter and dictionaries are embedded; no service or extra runtime.
	return gocc.New("t2s")
})

func simplifiedCopy(value string) string {
	if !strings.ContainsFunc(value, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return value
	}
	if strings.ContainsFunc(value, func(r rune) bool {
		return unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
	}) {
		return value // Japanese/Korean originals may also contain Han characters.
	}
	converter, err := simplifiedConverter()
	if err != nil {
		return value
	}
	return converter.Convert(value)
}

// Only presentation copy changes. Keep the stored source and installation
// identity (repository, Skill name/path, URLs, verification) byte-for-byte.
func simplifyProjectCopy(entry Entry) Entry {
	if entry.Kind != "project" || entry.Project == nil {
		return entry
	}
	project := *entry.Project
	project.SummaryZH = simplifiedCopy(project.SummaryZH)
	entry.Summary = simplifiedCopy(entry.Summary)
	if project.SummaryZH != "" {
		entry.Summary = project.SummaryZH
	}
	entry.Reason = simplifiedCopy(entry.Reason)
	if project.Skills != nil {
		project.Skills = append([]SkillRef{}, project.Skills...)
		for i := range project.Skills {
			project.Skills[i].DisplayName = simplifiedCopy(project.Skills[i].DisplayName)
			project.Skills[i].Description = simplifiedCopy(project.Skills[i].Description)
		}
	}
	entry.Project = &project
	return entry
}
