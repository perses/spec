// Copyright The Perses Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Command release is the release tooling of the Perses repositories. Everything specific to a repository is in
// config.go. Each command is wrapped by a make target, so the same command runs on a maintainer's machine and in CI.
// It never pushes, and never changes anything on GitHub or npm.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const usageText = `usage: release <command> [flags]

commands:
  bump --version=V                       set V in every version file
  verify-tag --tag=vV [--signature]      verify an existing release tag (branch, version files, and with
                                         --signature the GitHub-verified signature)
  npm-dist-tag --version=V               print the npm dist-tag of the release (next, latest or vX.Y)
  release-notes --version=V [--commit=C] print the release notes of V released at commit C (default HEAD)
  tag --version=V [--remote=R]           create the signed tag vV on the commit that merged the release PR,
                                         after the same checks as CI; never pushes
  check-cut --version=V                  check that V can be cut: newer than every release tag (and a beta
                                         when the configuration has BetasOnly)
  release-review --event=E [--pr=N]      the release-review check: a release PR needs an approval from
                                         someone other than the maintainer who ran the cut (CI only)

flags:`

// Config is the release configuration of a repository (see config.go).
type Config struct {
	// Repository is the GitHub repository (owner/name), for API reads and links.
	Repository string
	// NPMDirs are npm package directories: the version of their package.json and package-lock.json is bumped with
	// `npm version`. The first one gives the package whose npm dist-tags are read.
	NPMDirs []string
	// VersionFiles are the other files holding the version.
	VersionFiles []VersionFile
	// BetasOnly makes the release cut accept beta versions only.
	BetasOnly bool
}

// VersionFile is a file holding the version: the single capture group of Pattern, a regexp.
type VersionFile struct {
	Path    string
	Pattern string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usageText)
		os.Exit(2)
	}
	if err := runCommand(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}

func runCommand(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, usageText)
		fs.PrintDefaults()
	}
	version := fs.String("version", "", "release version, without the v prefix (e.g. 0.4.0-beta.2)")
	tag := fs.String("tag", "", "release tag (e.g. v0.4.0-beta.2)")
	remote := fs.String("remote", "origin", "git remote pointing to the GitHub repository")
	signature := fs.Bool("signature", false, "verify the tag signature with the GitHub API (CI only)")
	commit := fs.String("commit", "HEAD", "commit the release is made from")
	event := fs.String("event", "", "GitHub event that triggered the check (pull_request, pull_request_review, merge_group)")
	pr := fs.String("pr", "", "pull request number")
	if err := fs.Parse(args); err != nil {
		return err
	}
	files, err := newVersionFiles(config)
	if err != nil {
		return err
	}
	repo := config.Repository
	switch name {
	case "bump":
		v, err := ParseVersion(*version)
		if err != nil {
			return err
		}
		return files.bump(v)
	case "verify-tag":
		return verifyTag(files, *tag, *remote, *signature, repo)
	case "npm-dist-tag":
		v, err := ParseVersion(*version)
		if err != nil {
			return err
		}
		return npmDistTag(files, v)
	case "release-notes":
		v, err := ParseVersion(*version)
		if err != nil {
			return err
		}
		notes, err := releaseNotes(v, *commit, repo)
		if err != nil {
			return err
		}
		fmt.Print(notes)
		return nil
	case "tag":
		v, err := ParseVersion(*version)
		if err != nil {
			return err
		}
		return tagRelease(files, v, *remote)
	case "check-cut":
		allTags, err := tags()
		if err != nil {
			return err
		}
		v, err := checkCut(*version, allTags, config.BetasOnly)
		if err != nil {
			return err
		}
		fmt.Printf("%s can be cut\n", v)
		return nil
	case "release-review":
		return releaseReview(*event, repo, *pr)
	default:
		fs.Usage()
		return fmt.Errorf("unknown command %q", name)
	}
}

// run executes a command in dir ("" for the current directory) and returns its trimmed standard output.
func run(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("`%s %s` failed: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

func git(args ...string) (string, error) {
	return run("", "git", args...)
}

// gitSucceeds reports whether the git command exits with 0, for commands that answer with their exit code.
func gitSucceeds(args ...string) bool {
	return exec.Command("git", args...).Run() == nil
}

// tags returns every tag of the local repository.
func tags() ([]string, error) {
	out, err := git("tag", "--list")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}
