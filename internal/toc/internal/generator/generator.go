package generator

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const (
	tocStartMarker = "<!-- START_TABLE_OF_CONTENTS -->"
	tocEndMarker   = "<!-- END_TABLE_OF_CONTENTS -->"
)

// headingPattern matches ATX-style markdown headings (# through ######).
var headingPattern = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

// fenceOpenPattern matches the leading run of backticks or tildes that opens
// or closes a fenced code block, optionally followed by an info string.
var fenceOpenPattern = regexp.MustCompile("^(`{3,}|~{3,})")

// disallowedAnchorChars matches every rune that GitHub strips out of a
// heading before slugifying it: anything that is not a unicode letter,
// unicode number, space, hyphen, or underscore.
var disallowedAnchorChars = regexp.MustCompile(`[^\p{L}\p{N} _-]`)

// Generator handles the TOC generation for markdown files.
type Generator struct {
	targetFile      string
	maxDepth        int
	excludePatterns []string
}

// Heading represents a markdown heading discovered in the document.
type Heading struct {
	Level  int
	Text   string
	Anchor string
	Line   int
}

// NewGenerator creates a new Generator.
func NewGenerator(targetFile string, maxDepth int, excludePatterns []string) *Generator {
	return &Generator{
		targetFile:      targetFile,
		maxDepth:        maxDepth,
		excludePatterns: excludePatterns,
	}
}

// Generate creates a markdown table of contents from the target file's headings.
func (g *Generator) Generate() (string, error) {
	headings, err := g.extractHeadings()
	if err != nil {
		return "", err
	}
	documentHeadings, err := g.collectHeadings(false)
	if err != nil {
		return "", err
	}
	headings = omitDocumentTitle(documentHeadings, headings)

	minLevel := minHeadingLevel(headings)

	var sb strings.Builder
	sb.WriteString(tocStartMarker + "\n\n")
	sb.WriteString(renderEntries(headings, minLevel))
	sb.WriteString("\n" + tocEndMarker)
	return sb.String(), nil
}

// renderEntries renders the TOC as a hierarchical dotted outline: every
// heading carries its full path number (# -> 1, ## -> 1.1, ### -> 1.1.1),
// reflecting the heading depth. GitHub markdown has no native "1.1." list
// marker, so entries are emitted as escaped literal text - the leading dot is
// backslash-escaped so the line is not parsed as an ordered list - indented
// with &nbsp; per level and separated with <br> so each entry keeps its own
// line in a rendered README.
func renderEntries(headings []*Heading, minLevel int) string {
	var sb strings.Builder
	var counters []int
	for _, heading := range headings {
		rel := heading.Level - minLevel
		if rel < len(counters) {
			counters = counters[:rel+1]
		} else {
			for len(counters) <= rel {
				counters = append(counters, 0)
			}
		}
		counters[rel]++

		indent := strings.Repeat("&nbsp;", 3*rel)
		if alreadyNumbered(heading.Text) {
			sb.WriteString(fmt.Sprintf("%s[%s](#%s)<br>\n", indent, heading.Text, heading.Anchor))
			continue
		}
		marker := strings.Replace(dottedNumber(counters)+".", ".", `\.`, 1)
		sb.WriteString(fmt.Sprintf("%s%s [%s](#%s)<br>\n", indent, marker, heading.Text, heading.Anchor))
	}
	return sb.String()
}

// dottedNumber joins the per-level counters into a dotted path such as
// "1", "1.2", or "1.2.1".
func dottedNumber(counters []int) string {
	parts := make([]string, len(counters))
	for i, c := range counters {
		parts[i] = fmt.Sprintf("%d", c)
	}
	return strings.Join(parts, ".")
}

// existingNumberPrefix matches a leading outline number ("1. ", "1.2. ", ...)
// so re-numbering headings is idempotent.
var existingNumberPrefix = regexp.MustCompile(`^\d+(\.\d+)*\.\s+`)

// outlineNumberPrefix matches a heading that already carries its outline
// number, with or without a trailing dot: "1. Section" and "1.1 Subsection".
var outlineNumberPrefix = regexp.MustCompile(`^(\d+\.\s+|\d+\.\d+(?:\.\d+)*\.?\s+)`)

func alreadyNumbered(text string) bool {
	return outlineNumberPrefix.MatchString(text)
}

// headingLine records where a heading sits in the document and its clean text
// (with any existing outline number stripped).
type headingLine struct {
	index int
	level int
	text  string
}

// GenerateNumberedFile rewrites the document so every heading carries its
// hierarchical outline number (# -> "1.", ## -> "1.1.", ### -> "1.1.1.") and
// returns the full updated file content, including a refreshed TOC that links
// to the numbered headings. Numbering is idempotent: an existing number on a
// heading is stripped and recomputed.
func (g *Generator) GenerateNumberedFile() (string, error) {
	raw, err := os.ReadFile(g.targetFile)
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(raw), "\n")

	found := g.collectHeadingLines(lines)
	minLevel := 1
	for i, h := range found {
		if i == 0 || h.level < minLevel {
			minLevel = h.level
		}
	}

	anchorCounts := map[string]int{}
	var counters []int
	headings := make([]*Heading, 0, len(found))
	for _, h := range found {
		rel := h.level - minLevel
		if rel < len(counters) {
			counters = counters[:rel+1]
		} else {
			for len(counters) <= rel {
				counters = append(counters, 0)
			}
		}
		counters[rel]++

		numberedText := dottedNumber(counters) + ". " + h.text
		anchor := uniqueAnchor(createAnchor(numberedText), anchorCounts)
		lines[h.index] = strings.Repeat("#", h.level) + " " + numberedText
		headings = append(headings, &Heading{Level: h.level, Text: numberedText, Anchor: anchor})
	}

	numbered := strings.Join(lines, "\n")
	return g.GetFileWithUpdatedTOC(numbered, buildNumberedTOC(headings, minLevel)), nil
}

// collectHeadingLines returns every heading line eligible for numbering,
// skipping fenced code blocks and existing TOC blocks and stripping any
// existing outline number so re-runs stay stable.
func (g *Generator) collectHeadingLines(lines []string) []headingLine {
	var out []headingLine
	filter := &lineFilter{}
	for i, line := range lines {
		if !filter.inCodeFence && strings.TrimSpace(line) == "<!-- END_DOCS -->" {
			break
		}
		if filter.skip(line) {
			continue
		}
		matches := headingPattern.FindStringSubmatch(line)
		if len(matches) <= 2 {
			continue
		}
		level := len(matches[1])
		if g.maxDepth > 0 && level > g.maxDepth {
			continue
		}
		text := existingNumberPrefix.ReplaceAllString(strings.TrimSpace(matches[2]), "")
		if g.isExcluded(text) {
			continue
		}
		out = append(out, headingLine{index: i, level: level, text: text})
	}
	return out
}

// buildNumberedTOC lists already-numbered headings. Because the number is part
// of each heading (and thus the link text), entries are plain links indented
// with &nbsp; per level and broken with <br> - no escaping is needed.
func buildNumberedTOC(headings []*Heading, minLevel int) string {
	var sb strings.Builder
	sb.WriteString(tocStartMarker + "\n\n")
	for _, h := range headings {
		indent := strings.Repeat("&nbsp;", 3*(h.Level-minLevel))
		sb.WriteString(fmt.Sprintf("%s[%s](#%s)<br>\n", indent, h.Text, h.Anchor))
	}
	sb.WriteString("\n" + tocEndMarker)
	return sb.String()
}

// omitDocumentTitle drops a single leading H1 from the TOC. That heading is
// the document title; keeping it shifts every later entry one level down and
// repeats numbers already written on the section headings.
//
// The decision uses the unfiltered document headings. Depth and exclude
// filters must not turn a remaining H1 into a title, and --depth 1 must still
// list the H1 the caller asked for when that is the only heading left.
func omitDocumentTitle(documentHeadings, filtered []*Heading) []*Heading {
	if len(documentHeadings) == 0 || documentHeadings[0].Level != 1 {
		return filtered
	}
	h1 := 0
	for _, heading := range documentHeadings {
		if heading.Level == 1 {
			h1++
		}
	}
	if h1 != 1 {
		return filtered
	}
	if len(filtered) < 2 {
		return filtered
	}
	title := documentHeadings[0]
	if filtered[0].Level == title.Level && filtered[0].Text == title.Text {
		return filtered[1:]
	}
	return filtered
}

// minHeadingLevel returns the smallest heading level present in headings, or
// 1 when there are no headings. This is used to normalize indentation so a
// document that starts at ## renders its top-level entries with no indent.
func minHeadingLevel(headings []*Heading) int {
	min := 0
	for _, h := range headings {
		if min == 0 || h.Level < min {
			min = h.Level
		}
	}
	if min == 0 {
		return 1
	}
	return min
}

// lineFilter tracks scanning state so that lines inside fenced code blocks or
// an existing TOC block are excluded from heading extraction.
type lineFilter struct {
	inCodeFence bool
	fenceMarker string
	inTOCBlock  bool
}

// skip reports whether the current line should be ignored when looking for
// headings, updating the filter's internal state as it scans.
func (f *lineFilter) skip(line string) bool {
	if f.inTOCBlock {
		if strings.Contains(line, tocEndMarker) {
			f.inTOCBlock = false
		}
		return true
	}
	if strings.Contains(line, tocStartMarker) {
		f.inTOCBlock = true
		return true
	}

	if marker := fenceMarker(line); marker != "" {
		f.toggleFence(marker)
		return true
	}
	return f.inCodeFence
}

// toggleFence opens or closes a fenced code block based on the marker found
// on the current line.
func (f *lineFilter) toggleFence(marker string) {
	switch {
	case f.inCodeFence && marker == f.fenceMarker:
		f.inCodeFence = false
		f.fenceMarker = ""
	case !f.inCodeFence:
		f.inCodeFence = true
		f.fenceMarker = marker
	}
}

// fenceMarker returns "`" or "~" if line opens or closes a fenced code block,
// or "" if it does not.
func fenceMarker(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	match := fenceOpenPattern.FindString(trimmed)
	if match == "" {
		return ""
	}
	return match[:1]
}

// extractHeadings parses the target markdown file and returns its headings,
// skipping fenced code blocks and any existing TOC block.
func (g *Generator) extractHeadings() ([]*Heading, error) {
	return g.collectHeadings(true)
}

// collectHeadings returns the document headings. When applyFilters is true,
// depth and exclude options drop headings from the result.
func (g *Generator) collectHeadings(applyFilters bool) ([]*Heading, error) {
	content, err := os.ReadFile(g.targetFile)
	if err != nil {
		return nil, err
	}

	headings := []*Heading{}
	anchorCounts := map[string]int{}
	filter := &lineFilter{}

	for i, line := range strings.Split(string(content), "\n") {
		if !filter.inCodeFence && strings.TrimSpace(line) == "<!-- END_DOCS -->" {
			break
		}
		if filter.skip(line) {
			continue
		}

		if heading := g.parseHeadingLine(line, i+1, anchorCounts, applyFilters); heading != nil {
			headings = append(headings, heading)
		}
	}

	return headings, nil
}

// parseHeadingLine attempts to parse a single line as a markdown heading,
// applying depth filtering, exclusion patterns, and anchor deduplication.
// It returns nil when the line is not a qualifying heading.
func (g *Generator) parseHeadingLine(line string, lineNum int, anchorCounts map[string]int, applyFilters bool) *Heading {
	matches := headingPattern.FindStringSubmatch(line)
	if len(matches) <= 2 {
		return nil
	}

	level := len(matches[1])
	text := strings.TrimSpace(matches[2])
	if applyFilters {
		if g.maxDepth > 0 && level > g.maxDepth {
			return nil
		}
		if g.isExcluded(text) {
			return nil
		}
	}

	return &Heading{
		Level:  level,
		Text:   text,
		Anchor: uniqueAnchor(createAnchor(text), anchorCounts),
		Line:   lineNum,
	}
}

// isExcluded reports whether heading text matches any exclude pattern via a
// case-insensitive substring match. A nil or empty pattern list excludes nothing.
func (g *Generator) isExcluded(text string) bool {
	lowerText := strings.ToLower(text)
	for _, pattern := range g.excludePatterns {
		if pattern == "" {
			continue
		}
		if strings.Contains(lowerText, strings.ToLower(pattern)) {
			return true
		}
	}
	return false
}

// uniqueAnchor returns slug, or slug with a "-1", "-2", ... suffix if it has
// already been used earlier in the same Generate() call, matching GitHub's
// duplicate-heading anchor behavior. counts is mutated in place.
func uniqueAnchor(slug string, counts map[string]int) string {
	count := counts[slug]
	counts[slug] = count + 1
	if count == 0 {
		return slug
	}
	return fmt.Sprintf("%s-%d", slug, count)
}

// createAnchor generates a GitHub-compatible anchor slug from heading text,
// matching the behavior of github-slugger: lowercase, strip everything that
// isn't a unicode letter, unicode number, space, hyphen, or underscore, then
// turn each space into a hyphen. Consecutive hyphens are not collapsed and
// leading/trailing hyphens are not trimmed, since GitHub does neither.
func createAnchor(text string) string {
	trimmed := strings.TrimSpace(text)
	lowered := strings.ToLower(trimmed)
	stripped := disallowedAnchorChars.ReplaceAllString(lowered, "")
	return strings.ReplaceAll(stripped, " ", "-")
}

// UpdateFile writes the file with the TOC replaced or prepended, preserving
// the original file's permission bits.
func (g *Generator) UpdateFile(toc string) error {
	content, err := os.ReadFile(g.targetFile)
	if err != nil {
		return err
	}

	mode := os.FileMode(0644)
	if info, statErr := os.Stat(g.targetFile); statErr == nil {
		mode = info.Mode().Perm()
	}

	newContent := g.GetFileWithUpdatedTOC(string(content), toc)
	return os.WriteFile(g.targetFile, []byte(newContent), mode)
}

// GetFileWithUpdatedTOC returns the file content with the TOC block replaced
// in place, or the TOC prepended when no existing block is found. It does
// not write to disk, which makes it useful for dry-run previews.
func (g *Generator) GetFileWithUpdatedTOC(fileContent, toc string) string {
	startIdx := strings.Index(fileContent, tocStartMarker)
	endIdx := strings.Index(fileContent, tocEndMarker)

	if startIdx != -1 && endIdx != -1 && startIdx < endIdx {
		return fileContent[:startIdx] + toc + fileContent[endIdx+len(tocEndMarker):]
	}
	return toc + "\n" + fileContent
}
