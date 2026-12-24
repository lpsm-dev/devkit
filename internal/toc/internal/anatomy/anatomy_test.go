package anatomy

import (
	"strings"
	"testing"
)

func TestFormatRootREADMEProducesCanonicalAnatomy(t *testing.T) {
	input := `# DevKit

DevKit combines image maintenance and Markdown documentation.

## 1. Install and use

Run the script.
`
	got := Format(input, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")

	wantParts := []string{
		"<!-- BEGIN_DOCS -->",
		`<a name="readme-top"></a>`,
		"# DevKit",
		"DevKit combines image maintenance and Markdown documentation.",
		"[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)",
		"<!-- START_TABLE_OF_CONTENTS -->",
		"<!-- END_TABLE_OF_CONTENTS -->",
		"## 1. Install and use",
		"Run the script.",
		`<p align="right">(<a href="#readme-top">back to top</a>)</p>`,
		"<!-- END_DOCS -->",
	}
	for _, part := range wantParts {
		if !strings.Contains(got, part) {
			t.Errorf("formatted README missing %q\n%s", part, got)
		}
	}

	title := strings.Index(got, "# DevKit")
	desc := strings.Index(got, "DevKit combines image maintenance and Markdown documentation.")
	ci := strings.Index(got, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	toc := strings.Index(got, "<!-- START_TABLE_OF_CONTENTS -->")
	section := strings.Index(got, "## 1. Install and use")
	back := strings.LastIndex(got, `<p align="right">(<a href="#readme-top">back to top</a>)</p>`)
	if !(title < desc && desc < ci && ci < toc && toc < section && section < back) {
		t.Errorf("README parts are out of order:\n%s", got)
	}
	if strings.Count(got, "back to top") != 1 {
		t.Errorf("back to top should appear once, got %d\n%s", strings.Count(got, "back to top"), got)
	}
}

func TestFormatKeepsExistingCIBadgeAndDropsInnerBackToTop(t *testing.T) {
	input := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Reusable workflows

Este repositório reúne componentes de GitHub Actions.

[![CI](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml/badge.svg)](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. Visão geral](#1-visão-geral)<br>

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_TABLE_OF_CONTENTS -->

## 1. Visão geral

Os workflows preparam jobs completos.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	got := Format(input, "[CI](https://example.invalid/should-not-replace-existing)")
	if !strings.Contains(got, "[![CI](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml/badge.svg)](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml)") {
		t.Errorf("existing CI badge was lost:\n%s", got)
	}
	if strings.Contains(got, "https://example.invalid/should-not-replace-existing") {
		t.Errorf("existing CI badge should not be replaced:\n%s", got)
	}
	if strings.Count(got, "back to top") != 1 {
		t.Errorf("back to top should appear once, got %d\n%s", strings.Count(got, "back to top"), got)
	}
	if strings.Contains(got, "[1. Visão geral](#1-visão-geral)") == false {
		t.Errorf("existing summary entries were lost:\n%s", got)
	}
}

func TestCheckRejectsREADMEMissingCILabels(t *testing.T) {
	content := Format(`# DevKit

DevKit combines tools.

## 1. Install and use

Run the script.
`, "")
	err := Check(content)
	if err == nil {
		t.Fatal("Check should reject a README without CI labels")
	}
	if !strings.Contains(err.Error(), "missing CI badge") {
		t.Errorf("Check error = %q, want missing CI badge", err)
	}
}

func TestCheckRejectsCILabelsBeforeTheRestOfTheDescription(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Reusable workflows

Este repositório reúne componentes.

[![CI](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml/badge.svg)](https://github.com/lpsm-dev/reusable-workflows/actions/workflows/_ci.yaml)

Para começar, escolha um workflow.

<!-- START_TABLE_OF_CONTENTS -->

[1. Visão geral](#1-visão-geral)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. Visão geral

Texto.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	err := Check(content)
	if err == nil {
		t.Fatal("Check should reject CI labels placed before the rest of the description")
	}
}

func TestFormatKeepsACIBadgePlacedAboveTheTitle(t *testing.T) {
	input := `[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

# DevKit

DevKit combines tools.

## 1. Install and use

Run the script.
`
	got := Format(input, "")
	if !strings.Contains(got, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)]") {
		t.Errorf("CI badge above the title was dropped:\n%s", got)
	}
}

func TestCheckIgnoresH1AfterEndDocs(t *testing.T) {
	content := Format(`# DevKit

DevKit combines tools.

## 1. Install and use

Run the script.
`, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	content = strings.Replace(content, "<!-- START_TABLE_OF_CONTENTS -->\n", "<!-- START_TABLE_OF_CONTENTS -->\n\n[1. Install and use](#1-install-and-use)<br>\n", 1)
	content += "\n# Footer heading\n"
	if err := Check(content); err != nil {
		t.Fatalf("Check counted an H1 after END_DOCS: %v", err)
	}
}

func TestCheckRejectsLicenseBadgeAsCILabel(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a license badge as the CI label")
	}
}

func TestFormatMovesPreTitleIntroIntoTheDescription(t *testing.T) {
	got := Format("Intro sentence.\n\n# Title\n\nDesc\n\n## 1. One\n\nBody\n", "[CI](https://example.com/ci)")
	if !strings.Contains(got, "Intro sentence.") {
		t.Errorf("pre-title intro was dropped:\n%s", got)
	}
}

func TestCheckRejectsSocialBadgeAsCILabel(t *testing.T) {
	content := Format("# Title\n\nA real description.\n\n## 1. One\n\nBody\n", "[![Social](https://img.shields.io/badge/social-x-blue.svg)](https://example.com)")
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a social badge as the CI label")
	}
}

func TestCheckRejectsBackToTopBeforeSections(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

Desc

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

<p align="right">(<a href="#readme-top">back to top</a>)</p>

## 1. One

Body

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted back to top before the sections")
	}
}

func TestFormatKeepsMarkerSamplesInsideFences(t *testing.T) {
	input := `# Title

Desc

## 1. One

` + "```\n<!-- BEGIN_DOCS -->\n<!-- END_DOCS -->\n```\n"
	got := Format(input, "[CI](https://example.com/ci)")
	if !strings.Contains(got, "```\n<!-- BEGIN_DOCS -->\n<!-- END_DOCS -->\n```") {
		t.Errorf("fenced marker sample was changed:\n%s", got)
	}
	if !strings.Contains(got, "## 1. One") {
		t.Errorf("section after the sample was lost:\n%s", got)
	}
}

func TestCheckRejectsREADMEWithoutSections(t *testing.T) {
	content := Format("# Title\n\nA real description.\n\n## 1. One\n\nBody\n", "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	content = strings.Replace(content, "<!-- START_TABLE_OF_CONTENTS -->\n", "<!-- START_TABLE_OF_CONTENTS -->\n\n[1. One](#1-one)<br>\n", 1)
	content = strings.Replace(content, "## 1. One\n\nBody\n", "", 1)
	err := Check(content)
	if err == nil {
		t.Fatal("Check accepted a README without sections")
	}
	if !strings.Contains(err.Error(), "missing sections") {
		t.Fatalf("Check error = %q, want missing sections", err)
	}
}

func TestCheckAcceptsH3SectionsAndFencedHeadingSamples(t *testing.T) {
	h3 := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[Detail](#detail)<br>

<!-- END_TABLE_OF_CONTENTS -->

### Detail

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(h3); err != nil {
		t.Fatalf("Check rejected H3 sections: %v", err)
	}

	fenced := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

` + "```\n## Example heading\n```\n" + `
[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(fenced); err != nil {
		t.Fatalf("Check treated a fenced heading as a section: %v", err)
	}
}

func TestCheckRejectsEmptySummary(t *testing.T) {
	content := Format("# Title\n\nA real description.\n\n## 1. One\n\nBody\n", "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	if err := Check(content); err == nil {
		t.Fatal("Check accepted an empty summary while sections exist")
	}
}

func TestCheckRejectsSummaryAfterSections(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

## 1. One

Body

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a summary after the sections")
	}
}

func TestFormatKeepsYAMLFrontmatterAboveTheTitle(t *testing.T) {
	input := `---
created: 2024-03-08
---

# Vault pessoal

Este vault é o segundo cérebro.

## 1. Começar

Texto.
`
	got := Format(input, "[CI](https://github.com/lpsm-dev/second-brain/actions/workflows/_task-check.yaml)")
	if !strings.HasPrefix(got, "---\ncreated: 2024-03-08\n---\n") {
		t.Errorf("frontmatter moved away from the top:\n%s", got)
	}
	if strings.Contains(got, "# Vault pessoal\n\n---\n") {
		t.Errorf("frontmatter landed under the title:\n%s", got)
	}
	got = strings.Replace(got, "<!-- START_TABLE_OF_CONTENTS -->\n", "<!-- START_TABLE_OF_CONTENTS -->\n\n[1. Começar](#1-começar)<br>\n", 1)
	if err := Check(got); err != nil {
		t.Fatalf("Check rejected a README with frontmatter: %v\n%s", err, got)
	}
}

func TestFormatUpgradesPlainCILinkToBadge(t *testing.T) {
	input := `# DevKit

DevKit combines tools.

[CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

## 1. Install and use

Run the script.
`
	got := Format(input, "")
	want := "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)"
	if !strings.Contains(got, want) {
		t.Errorf("plain CI link was not upgraded to a badge:\n%s", got)
	}
	if strings.Contains(got, "\n[CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)\n") {
		t.Errorf("plain CI link remained:\n%s", got)
	}
}

func TestCheckRejectsPlainCILink(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a plain CI link instead of a badge")
	}
}

func TestCheckRejectsBareCIBadgeImage(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a bare CI badge image")
	}
}

func TestCheckIgnoresFrontmatterCommentHeadings(t *testing.T) {
	content := `---
# note
created: 2024-03-08
---
<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err != nil {
		t.Fatalf("Check treated a frontmatter comment as a heading: %v", err)
	}
}

func TestCheckAcceptsShieldsCIBadge(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![CI](https://img.shields.io/badge/CI-passing-green)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err != nil {
		t.Fatalf("Check rejected a shields CI badge: %v", err)
	}
}

func TestCheckRejectsPlainCILinkBesideBadge(t *testing.T) {
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# Title

A real description.

[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)
[CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

<!-- START_TABLE_OF_CONTENTS -->

[1. One](#1-one)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. One

Body

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := Check(content); err == nil {
		t.Fatal("Check accepted a plain CI link beside a badge")
	}
}

func TestCheckAcceptsFormattedREADME(t *testing.T) {
	content := Format(`# DevKit

DevKit combines tools.

## 1. Install and use

Run the script.
`, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	content = strings.Replace(content, "<!-- START_TABLE_OF_CONTENTS -->\n", "<!-- START_TABLE_OF_CONTENTS -->\n\n[1. Install and use](#1-install-and-use)<br>\n", 1)
	if err := Check(content); err != nil {
		t.Fatalf("Check rejected a formatted README: %v\n%s", err, content)
	}
}

func TestFormatPreservesContentAfterEndDocs(t *testing.T) {
	input := `# DevKit

DevKit combines tools.

## 1. Install and use

Run the script.

<!-- END_DOCS -->

## Footer
This footer must survive.
`
	got := Format(input, "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)")
	if !strings.Contains(got, "This footer must survive.") {
		t.Errorf("content after END_DOCS was lost:\n%s", got)
	}
}
