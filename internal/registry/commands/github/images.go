package github

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-github/v50/github"

	"github.com/lpsm-dev/devkit/internal/registry/internal/consts"
	log "github.com/lpsm-dev/devkit/internal/registry/internal/log"
	"github.com/lpsm-dev/devkit/internal/registry/internal/utils"
	gh "github.com/lpsm-dev/devkit/internal/registry/pkg/github"
	"github.com/spf13/cobra"
)

const Day = 24

var dryRun, untagged bool
var olderThan int

func NewCmdImages() *cobra.Command {
	var imagesCmd = &cobra.Command{
		Use:   "images",
		Short: "Perform prune images operation on GitHub Registry (ghcr.io)",
		Long:  ``,
		Run: func(cmd *cobra.Command, args []string) {
			runImages()
		},
	}
	imagesCmd.PersistentFlags().BoolVarP(&dryRun, "dry-run", "d", false, "Controlling whether to execute the action as a dry-run")
	imagesCmd.PersistentFlags().BoolVarP(&untagged, "untagged", "u", false, "Boolean controlling whether untagged versions should be pruned")
	imagesCmd.PersistentFlags().IntVarP(&olderThan, "older-than", "o", 0, "Minimum age in days of a version before it is pruned")
	return imagesCmd
}

func runImages() {
	fmt.Printf(consts.ASCIIPrune)
	checkCmdParams()

	// Auth in github client
	ctx := context.Background()
	client, err := gh.NewClient(ctx, token, username, "")
	if err != nil {
		log.Fatal(err)
	}

	pkgVersions, err := client.GetAllContainerPackagesVersions(ctx, container)
	if err != nil {
		log.Errorf("List all container package versions: %v", err)
	}

	size := len(pkgVersions)

	log.Infof("Package: %s", utils.DecodeParam(container))
	log.Infof("We have %v versions in this package", size)

	now := time.Now().UTC()

	for _, pkg := range pkgVersions {
		if matchesRetention(pkg, now, untagged, olderThan) {
			client.DeleteContainerPackageVersion(ctx, container, pkg, dryRun)
		}
	}
}

func matchesRetention(pkg *github.PackageVersion, now time.Time, untagged bool, olderThan int) bool {
	if pkg == nil || pkg.Metadata == nil || pkg.Metadata.Container == nil {
		// Incomplete metadata cannot establish that an image is untagged.
		untagged = false
	}
	if pkg == nil {
		return false
	}
	if untagged && len(pkg.Metadata.Container.Tags) == 0 {
		return true
	}
	return olderThan > 0 && pkg.CreatedAt != nil && int(now.Sub(pkg.CreatedAt.Time).Hours()/Day) > olderThan
}

func checkCmdParams() {
	container = utils.EncodeParam(container)
	if utils.IsEmpty(token) {
		log.Fatalln("Please, set a GitHub API Token")
	}

	if utils.IsEmpty(username) {
		log.Fatalln("Please, set a GitHub User/Organization Name")
	}

	if utils.IsEmpty(container) {
		log.Fatalln("Please, set a GitHub Container Name")
	}
}
