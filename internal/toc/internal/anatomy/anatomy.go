package anatomy

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	beginDocsMarker = "<!-- BEGIN_DOCS -->"
	endDocsMarker   = "<!-- END_DOCS -->"
	readmeAnchor    = `<a name="readme-top"></a>`
	tocStartMarker  = "<!-- START_TABLE_OF_CONTENTS -->"
	tocEndMarker    = "<!-- END_TABLE_OF_CONTENTS -->"
	backToTopLink   = `<p align="right">(<a href="#readme-top">back to top</a>)</p>`
)

var (
	h1Pattern         = regexp.MustCompile(`^#\s+(.+)$`)
	fencePattern      = regexp.MustCompile("^(`{3,}|~{3,})")
	ciLinkPattern     = regexp.MustCompile(`^\[CI\]\(.+\)$`)
	workflowPattern   = regexp.MustCompile(`actions/workflows/`)
	anyHeadingPattern = regexp.MustCompile(`^#{1,6}\s+`)
	ciTokenPattern    = regexp.MustCompile(`(?i)(^|[^A-Za-z])CI([^A-Za-z]|$)`)
)

// Format rewrites a root README into the shared anatomy:
// title, description, CI labels, summary, sections, and one back-to-top link
// at the end. Existing CI labels stay. When none exist, ciLabel is inserted
// if it is not empty.
func Format(content, ciLabel string) string {
	front, content := splitFrontmatter(content)
	body, trailing := splitTrailing(content)
	parsed := parse(body)
	if parsed.title == "" {
		return front + content
	}

	labels := upgradeCILabels(parsed.ciLabels)
	if len(labels) == 0 && strings.TrimSpace(ciLabel) != "" {
		labels = []string{upgradeCILabel(strings.TrimSpace(ciLabel))}
	}

	var sb strings.Builder
	sb.WriteString(beginDocsMarker)
	sb.WriteString("\n")
	sb.WriteString(readmeAnchor)
	sb.WriteString("\n\n")
	sb.WriteString("# ")
	sb.WriteString(parsed.title)
	sb.WriteString("\n")
	if parsed.description != "" {
		sb.WriteString("\n")
		sb.WriteString(parsed.description)
		sb.WriteString("\n")
	}
	if len(labels) > 0 {
		sb.WriteString("\n")
		sb.WriteString(strings.Join(labels, "\n"))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	sb.WriteString(tocStartMarker)
	sb.WriteString("\n")
	if parsed.tocBody != "" {
		sb.WriteString("\n")
		sb.WriteString(parsed.tocBody)
		sb.WriteString("\n")
	} else {
		sb.WriteString("\n")
	}
	sb.WriteString(tocEndMarker)
	sb.WriteString("\n")
	if parsed.sections != "" {
		sb.WriteString("\n")
		sb.WriteString(parsed.sections)
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	sb.WriteString(backToTopLink)
	sb.WriteString("\n\n")
	sb.WriteString(endDocsMarker)
	if trailing != "" {
		sb.WriteString(trailing)
	} else {
		sb.WriteString("\n")
	}
	return front + sb.String()
}

func splitFrontmatter(content string) (string, string) {
	if !strings.HasPrefix(content, "---\n") {
		return "", content
	}
	rest := content[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end == -1 {
		return "", content
	}
	front := content[:len("---\n")+end+len("\n---\n")]
	return front, content[len(front):]
}

// Check reports whether a root README already follows the shared anatomy.
func Check(content string) error {
	problems := append(markerProblems(content), contentProblems(content)...)
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(problems, "; "))
}

func markerProblems(content string) []string {
	var problems []string
	required := []struct {
		marker  string
		problem string
	}{
		{beginDocsMarker, "missing " + beginDocsMarker},
		{readmeAnchor, "missing readme-top anchor"},
		{tocStartMarker, "missing table of contents markers"},
		{tocEndMarker, "missing table of contents markers"},
		{endDocsMarker, "missing " + endDocsMarker},
	}
	seenTOC := false
	for _, item := range required {
		if strings.Contains(content, item.marker) {
			continue
		}
		if item.marker == tocStartMarker || item.marker == tocEndMarker {
			if seenTOC {
				continue
			}
			seenTOC = true
		}
		problems = append(problems, item.problem)
	}
	if strings.Count(content, backToTopLink) != 1 {
		problems = append(problems, "back to top must appear once, at the end")
	} else if !backToTopAtEnd(content) {
		problems = append(problems, "back to top must come after the sections")
	}
	return problems
}

func contentProblems(content string) []string {
	var problems []string
	parsed := parse(documentBody(content))
	if parsed.title == "" {
		problems = append(problems, "missing document title")
	}
	if strings.TrimSpace(parsed.description) == "" {
		problems = append(problems, "missing description")
	}
	if !hasCIBadge(parsed.ciLabels) {
		problems = append(problems, "missing CI badge")
	} else if !labelsFollowDescription(content) {
		problems = append(problems, "CI labels must come after the description and before the summary")
	}
	if strings.TrimSpace(parsed.sections) == "" {
		problems = append(problems, "missing sections")
	}
	if strings.TrimSpace(parsed.tocBody) == "" {
		problems = append(problems, "missing summary entries")
	}
	if !summaryBeforeSections(content) {
		problems = append(problems, "summary must come before the sections")
	}
	if h1Count(documentBody(content)) != 1 {
		problems = append(problems, "root README must have one H1 title")
	}
	return problems
}

func summaryBeforeSections(content string) bool {
	body := documentBody(content)
	tocAt := firstMarkerOutsideFence(body, tocStartMarker)
	sectionAt := firstSectionOutsideFence(body)
	if tocAt < 0 || sectionAt < 0 {
		return false
	}
	return tocAt < sectionAt
}

func firstMarkerOutsideFence(content, marker string) int {
	inFence := false
	fenceMark := ""
	offset := 0
	for _, line := range strings.Split(content, "\n") {
		if mark := fenceMarker(line); mark != "" {
			inFence, fenceMark = toggleFence(inFence, fenceMark, mark)
		} else if !inFence && strings.TrimSpace(line) == marker {
			return offset
		}
		offset += len(line) + 1
	}
	return -1
}

func firstSectionOutsideFence(content string) int {
	inFence := false
	fenceMark := ""
	offset := 0
	seenTitle := false
	for _, line := range strings.Split(content, "\n") {
		if mark := fenceMarker(line); mark != "" {
			inFence, fenceMark = toggleFence(inFence, fenceMark, mark)
		} else if !inFence && h1Pattern.MatchString(line) && !seenTitle {
			seenTitle = true
		} else if !inFence && seenTitle && headingLine(line) {
			return offset
		}
		offset += len(line) + 1
	}
	return -1
}

type document struct {
	title       string
	description string
	ciLabels    []string
	tocBody     string
	sections    string
}

func splitTrailing(content string) (string, string) {
	idx := lastMarkerOutsideFence(content, endDocsMarker)
	if idx == -1 {
		return content, ""
	}
	return content[:idx], content[idx+len(endDocsMarker):]
}

func lastMarkerOutsideFence(content, marker string) int {
	inFence := false
	fenceMark := ""
	offset := 0
	last := -1
	for _, line := range strings.Split(content, "\n") {
		if mark := fenceMarker(line); mark != "" {
			inFence, fenceMark = toggleFence(inFence, fenceMark, mark)
		} else if !inFence && strings.TrimSpace(line) == marker {
			last = offset
		}
		offset += len(line) + 1
	}
	return last
}

func splitBody(content string) string {
	body, _ := splitTrailing(content)
	return body
}

func documentBody(content string) string {
	_, rest := splitFrontmatter(content)
	return splitBody(rest)
}

type parser struct {
	doc        document
	inFence    bool
	fenceMark  string
	inTOC      bool
	seenTitle  bool
	preamble   []string
	tocLines   []string
	sectionBuf []string
}

func parse(content string) document {
	p := &parser{}
	for _, line := range strings.Split(content, "\n") {
		p.consume(line)
	}
	p.doc.ciLabels, p.doc.description = splitPreamble(p.preamble)
	p.doc.tocBody = strings.TrimSpace(strings.Join(p.tocLines, "\n"))
	p.doc.sections = strings.TrimSpace(strings.Join(p.sectionBuf, "\n"))
	return p.doc
}

func (p *parser) consume(line string) {
	if mark := fenceMarker(line); mark != "" {
		p.inFence, p.fenceMark = toggleFence(p.inFence, p.fenceMark, mark)
	}
	trimmed := strings.TrimSpace(line)
	if p.takeTOC(trimmed, line) {
		return
	}
	if !p.inFence && isMarker(trimmed) {
		return
	}
	if !p.seenTitle {
		if p.takeTitle(line) {
			return
		}
		if trimmed != "" {
			p.preamble = append(p.preamble, line)
		}
		return
	}
	p.takeBody(line)
}

func (p *parser) takeTOC(trimmed, line string) bool {
	if !p.inFence && trimmed == tocStartMarker {
		p.inTOC = true
		return true
	}
	if !p.inTOC {
		return false
	}
	if trimmed == tocEndMarker {
		p.inTOC = false
		return true
	}
	if trimmed != backToTopLink {
		p.tocLines = append(p.tocLines, line)
	}
	return true
}

func (p *parser) takeTitle(line string) bool {
	if p.inFence {
		return false
	}
	match := h1Pattern.FindStringSubmatch(line)
	if match == nil {
		return false
	}
	p.doc.title = strings.TrimSpace(match[1])
	p.seenTitle = true
	return true
}

func (p *parser) takeBody(line string) {
	if !p.inFence && headingLine(line) || len(p.sectionBuf) > 0 {
		p.sectionBuf = append(p.sectionBuf, line)
		return
	}
	p.preamble = append(p.preamble, line)
}

func isMarker(trimmed string) bool {
	return trimmed == beginDocsMarker || trimmed == endDocsMarker || trimmed == readmeAnchor || trimmed == backToTopLink
}

func splitPreamble(lines []string) ([]string, string) {
	var labels []string
	var desc []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isCILabel(trimmed) {
			labels = append(labels, trimmed)
			continue
		}
		desc = append(desc, line)
	}
	return labels, strings.TrimSpace(strings.Join(desc, "\n"))
}

func labelsFollowDescription(content string) bool {
	parsed := parse(documentBody(content))
	if parsed.description == "" || len(parsed.ciLabels) == 0 {
		return false
	}
	descAt := strings.Index(content, parsed.description)
	labelAt := strings.Index(content, parsed.ciLabels[0])
	tocAt := strings.Index(content, tocStartMarker)
	return descAt >= 0 && labelAt > descAt && tocAt > labelAt
}

func isCILabel(line string) bool {
	if line == "" {
		return false
	}
	if !strings.HasPrefix(line, "[![") && !ciLinkPattern.MatchString(line) {
		return false
	}
	return ciTokenPattern.MatchString(line) || workflowPattern.MatchString(line)
}

func hasCIBadge(labels []string) bool {
	found := false
	for _, label := range labels {
		if plainCIAnywherePattern.MatchString(label) {
			return false
		}
		if strings.Contains(label, "[![") && strings.Contains(label, "](") && ciTokenPattern.MatchString(label) {
			found = true
		}
	}
	return found
}

var plainCILinkPattern = regexp.MustCompile(`^\[CI\]\((https://github\.com/[^)\s]+/actions/workflows/[^)\s]+)\)$`)

func upgradeCILabels(labels []string) []string {
	upgraded := make([]string, 0, len(labels))
	for _, label := range labels {
		upgraded = append(upgraded, upgradeCILabel(label))
	}
	return upgraded
}

var plainCIAnywherePattern = regexp.MustCompile(`(^|[^!])\[CI\]\(`)
var plainCITokenPattern = regexp.MustCompile(`(^|[^!])\[CI\]\((https://github\.com/[^)\s]+/actions/workflows/[^)\s]+)\)`)

func upgradeCILabel(label string) string {
	return plainCITokenPattern.ReplaceAllStringFunc(label, func(token string) string {
		match := plainCITokenPattern.FindStringSubmatch(token)
		if match == nil {
			return token
		}
		prefix := match[1]
		return prefix + "[![CI](" + match[2] + "/badge.svg)](" + match[2] + ")"
	})
}

func backToTopAtEnd(content string) bool {
	body := documentBody(content)
	linkAt := strings.LastIndex(body, backToTopLink)
	if linkAt < 0 {
		return false
	}
	sectionAt := lastSectionOutsideFence(body)
	return linkAt > sectionAt && linkAt > firstMarkerOutsideFence(body, tocEndMarker)
}

func lastSectionOutsideFence(content string) int {
	inFence := false
	fenceMark := ""
	offset := 0
	seenTitle := false
	last := -1
	for _, line := range strings.Split(content, "\n") {
		if mark := fenceMarker(line); mark != "" {
			inFence, fenceMark = toggleFence(inFence, fenceMark, mark)
		} else if !inFence && h1Pattern.MatchString(line) && !seenTitle {
			seenTitle = true
		} else if !inFence && seenTitle && headingLine(line) {
			last = offset
		}
		offset += len(line) + 1
	}
	return last
}

// HasTitle reports whether the document has an H1 outside fenced code.
func HasTitle(content string) bool {
	return h1Count(documentBody(content)) > 0
}

func headingLine(line string) bool {
	return anyHeadingPattern.MatchString(line)
}

func h1Count(content string) int {
	count := 0
	inFence := false
	fenceMark := ""
	for _, line := range strings.Split(content, "\n") {
		if mark := fenceMarker(line); mark != "" {
			inFence, fenceMark = toggleFence(inFence, fenceMark, mark)
			continue
		}
		if !inFence && h1Pattern.MatchString(line) {
			count++
		}
	}
	return count
}

func fenceMarker(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	match := fencePattern.FindString(trimmed)
	if match == "" {
		return ""
	}
	return match[:1]
}

func toggleFence(inFence bool, current, marker string) (bool, string) {
	switch {
	case inFence && marker == current:
		return false, ""
	case !inFence:
		return true, marker
	default:
		return inFence, current
	}
}
