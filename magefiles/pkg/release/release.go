// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package release renders the artifacts a release publishes: the component manifest clusterctl
// installs and the clusterctl metadata beside it. The shape mirrors
// cluster-api-addon-provider-zarf's magefiles/pkg/release, with one difference: the controller
// image tag in config/manager/kustomization.yaml is owned by release-please (it is an
// extra-file with an x-release-please-version marker), so Manifests verifies the pin instead
// of rewriting it - a `kustomize edit` here would strip the marker release-please looks for.
package release

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Dir is where release artifacts land. Gitignored build output, recreated on every render.
const Dir = "out"

// newTagPattern extracts the controller image tag config/manager/kustomization.yaml pins,
// without swallowing the x-release-please-version comment after it.
var newTagPattern = regexp.MustCompile(`(?m)^\s*newTag: (\S+)`)

// pinnedTag returns the controller image tag the kustomization pins.
func pinnedTag(kustomization []byte) (string, error) {
	match := newTagPattern.FindSubmatch(kustomization)
	if match == nil {
		return "", fmt.Errorf("config/manager/kustomization.yaml pins no newTag")
	}
	return string(match[1]), nil
}

// checkTag fails when a non-snapshot render is about to publish a manifest naming an image tag
// the release will not push. Snapshot versions are exempt: they are local test builds, and
// release-please has not bumped the pin for them by definition.
func checkTag(pinned, tag string) error {
	if strings.HasSuffix(tag, "-snapshot") || pinned == tag {
		return nil
	}
	return fmt.Errorf("config/manager/kustomization.yaml pins the controller image at %q, not %q - release-please owns that pin, so a mismatch at a release tag means the tag was not cut by release-please", pinned, tag)
}

// Manifests renders out/ipam-components.yaml - the component manifest clusterctl installs,
// whose controller image release-please pinned at tag - and stages out/metadata.yaml beside
// it. goreleaser runs it as a before hook at the release version.
func Manifests(tag string) error {
	if tag == "" {
		return fmt.Errorf("a tag is required: release:manifests <tag>")
	}
	kustomization, err := os.ReadFile(filepath.Join("config", "manager", "kustomization.yaml"))
	if err != nil {
		return err
	}
	pinned, err := pinnedTag(kustomization)
	if err != nil {
		return err
	}
	if err := checkTag(pinned, tag); err != nil {
		return err
	}

	if err := os.RemoveAll(Dir); err != nil {
		return err
	}
	if err := os.MkdirAll(Dir, 0o755); err != nil {
		return err
	}

	build := exec.Command("go", "tool", "kustomize", "build", filepath.Join("config", "default"),
		"-o", filepath.Join(Dir, "ipam-components.yaml"))
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("rendering the component manifest: %w", err)
	}

	metadata, err := os.ReadFile("metadata.yaml")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(Dir, "metadata.yaml"), metadata, 0o644) //nolint:gosec // manifest
}
