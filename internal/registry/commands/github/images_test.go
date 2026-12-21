package github

import (
	"testing"
	"time"

	"github.com/google/go-github/v50/github"
)

func TestRegistryRetentionUsesEitherRule(t *testing.T) {
	now := time.Now().UTC()
	old := &github.Timestamp{Time: now.Add(-49 * time.Hour)}
	boundary := &github.Timestamp{Time: now.Add(-48 * time.Hour)}
	tagged := &github.PackageVersion{CreatedAt: old,
		Metadata: &github.PackageMetadata{Container: &github.PackageContainerMetadata{Tags: []string{"stable"}}}}
	untagged := &github.PackageVersion{CreatedAt: boundary,
		Metadata: &github.PackageMetadata{Container: &github.PackageContainerMetadata{}}}
	for _, test := range []struct {
		image       *github.PackageVersion
		withoutTags bool
		days        int
		want        bool
	}{
		{tagged, true, 2, false},
		{tagged, true, 1, true},
		{untagged, true, 2, true},
		{untagged, false, 2, false},
		{untagged, false, 0, false},
		{&github.PackageVersion{CreatedAt: old}, true, 0, false},
		{&github.PackageVersion{CreatedAt: old}, false, 1, false},
	} {
		if got := matchesRetention(test.image, now, test.withoutTags, test.days); got != test.want {
			t.Errorf("untagged=%v days=%d got %v want %v", test.withoutTags, test.days, got, test.want)
		}
	}
}
