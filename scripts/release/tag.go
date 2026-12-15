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

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// This file handles release tags: verifying them (locally and, in CI, the signature with the GitHub API) and creating
// them with `make tag`. Both run the same checks, in verifyCommit.

// verifyCommit runs the checks shared by `make tag` and the CI verification of a tag: the commit is on the branch the
// version must be released from (as known by the remote-tracking branch), and the version files match the version.
func verifyCommit(files versionFiles, v Version, commit string, remote string) []error {
	var errs []error
	branchRef := remote + "/" + v.ReleaseBranch()
	if !gitSucceeds("rev-parse", "--verify", "--quiet", "refs/remotes/"+branchRef) {
		errs = append(errs, fmt.Errorf("branch %s not found: %s must be released from %s", branchRef, v.Tag(), v.ReleaseBranch()))
	} else if !gitSucceeds("merge-base", "--is-ancestor", commit, "refs/remotes/"+branchRef) {
		errs = append(errs, fmt.Errorf("commit %s is not on %s: %s must be released from %s", commit, branchRef, v.Tag(), v.ReleaseBranch()))
	}
	return append(errs, files.check(files.at(commit), v)...)
}

// fetchReleaseBranch updates the remote-tracking branch the version must be released from. A missing branch is
// reported by verifyCommit.
func fetchReleaseBranch(v Version, remote string) {
	branch := v.ReleaseBranch()
	_, _ = git("fetch", "--quiet", remote, fmt.Sprintf("+refs/heads/%s:refs/remotes/%s/%s", branch, remote, branch))
}

// parseTagRef reads the response of GET repos/{repo}/git/ref/tags/{tag} and returns the SHA of the tag object.
func parseTagRef(data []byte) (string, error) {
	var ref struct {
		Object struct {
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"object"`
	}
	if err := json.Unmarshal(data, &ref); err != nil {
		return "", fmt.Errorf("unable to read the tag reference: %w", err)
	}
	if ref.Object.Type != "tag" {
		return "", fmt.Errorf("not an annotated tag (the reference points to a %q): release tags must be created with `make tag`", ref.Object.Type)
	}
	return ref.Object.SHA, nil
}

// parseTagVerification reads the response of GET repos/{repo}/git/tags/{sha} and returns the tagged commit when GitHub
// verified the signature.
func parseTagVerification(data []byte) (string, error) {
	var tag struct {
		Object struct {
			Type string `json:"type"`
			SHA  string `json:"sha"`
		} `json:"object"`
		Verification struct {
			Verified bool   `json:"verified"`
			Reason   string `json:"reason"`
		} `json:"verification"`
	}
	if err := json.Unmarshal(data, &tag); err != nil {
		return "", fmt.Errorf("unable to read the tag object: %w", err)
	}
	if !tag.Verification.Verified {
		return "", fmt.Errorf("the tag signature is not verified by GitHub (reason: %s)", tag.Verification.Reason)
	}
	if tag.Object.Type != "commit" {
		return "", fmt.Errorf("the tag does not point to a commit but to a %q", tag.Object.Type)
	}
	return tag.Object.SHA, nil
}

// verifyGitHubSignature checks with the GitHub API that the tag is an annotated tag whose signature GitHub verified,
// and that it points to commit. It only reads from GitHub.
func verifyGitHubSignature(repo string, tag string, commit string) error {
	refJSON, err := run("", "gh", "api", fmt.Sprintf("repos/%s/git/ref/tags/%s", repo, tag))
	if err != nil {
		return err
	}
	tagSHA, err := parseTagRef([]byte(refJSON))
	if err != nil {
		return err
	}
	tagJSON, err := run("", "gh", "api", fmt.Sprintf("repos/%s/git/tags/%s", repo, tagSHA))
	if err != nil {
		return err
	}
	tagged, err := parseTagVerification([]byte(tagJSON))
	if err != nil {
		return err
	}
	if tagged != commit {
		return fmt.Errorf("the tag on GitHub points to %s, but the local tag points to %s", tagged, commit)
	}
	return nil
}

// verifyTag verifies an existing tag. With signature, it also checks the signature with the GitHub API, which only CI
// does: locally, the tag doesn't exist on GitHub yet.
func verifyTag(files versionFiles, tag string, remote string, signature bool, repo string) error {
	v, err := ParseTag(tag)
	if err != nil {
		return err
	}
	commit, err := git("rev-parse", "--verify", "--quiet", "refs/tags/"+tag+"^{commit}")
	if err != nil {
		return fmt.Errorf("tag %s not found locally", tag)
	}
	fetchReleaseBranch(v, remote)
	errs := verifyCommit(files, v, commit, remote)
	if signature {
		if err := verifyGitHubSignature(repo, tag, commit); err != nil {
			errs = append(errs, err)
		}
	} else {
		fmt.Println("signature: not checked locally (checked by CI with the GitHub API)")
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s failed verification:\n  - %w", tag, joinErrors(errs))
	}
	fmt.Printf("%s (commit %s) passed verification\n", tag, commit)
	return nil
}

// joinErrors joins errors as a bullet list.
func joinErrors(errs []error) error {
	msg := ""
	for i, err := range errs {
		if i > 0 {
			msg += "\n  - "
		}
		msg += err.Error()
	}
	return errors.New(msg)
}

// findReleaseCommit returns the commit that merged the release PR of v on the remote-tracking branch v is released
// from. It must be unique.
func findReleaseCommit(v Version, remote string) (string, error) {
	branchRef := "refs/remotes/" + remote + "/" + v.ReleaseBranch()
	out, err := git("log", "--first-parent", "--format=%H %s", branchRef)
	if err != nil {
		return "", fmt.Errorf("unable to read %s/%s: %w", remote, v.ReleaseBranch(), err)
	}
	var commits []string
	for _, line := range strings.Split(out, "\n") {
		sha, subject, ok := strings.Cut(line, " ")
		if ok && isReleaseCommitSubject(subject, v) {
			commits = append(commits, sha)
		}
	}
	switch len(commits) {
	case 0:
		return "", fmt.Errorf("no commit %q on %s/%s: merge the release PR first", releasePRTitle(v), remote, v.ReleaseBranch())
	case 1:
		return commits[0], nil
	default:
		return "", fmt.Errorf("%d commits %q on %s/%s (%s): tag the right one by hand after checking", len(commits), releasePRTitle(v), remote, v.ReleaseBranch(), strings.Join(commits, ", "))
	}
}

// checkTagAbsent fails if the tag exists locally or, when remote is not empty, on the remote.
func checkTagAbsent(tag string, remote string) error {
	if gitSucceeds("rev-parse", "--verify", "--quiet", "refs/tags/"+tag) {
		return fmt.Errorf("tag %s already exists locally: release tags can't be moved, release the next version instead", tag)
	}
	if remote == "" {
		return nil
	}
	out, err := git("ls-remote", "--tags", remote, "refs/tags/"+tag)
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("tag %s already exists on %s: release tags can't be moved, release the next version instead", tag, remote)
	}
	return nil
}

// checkSigningConfig fails when git has no signing key, before anything is created.
func checkSigningConfig() error {
	key, _ := git("config", "--get", "user.signingkey")
	if key == "" {
		return fmt.Errorf(`git has no signing key (user.signingkey is empty). Configure one that is registered on your GitHub account:
  GPG: git config --global user.signingkey <key id>
  SSH: git config --global gpg.format ssh && git config --global user.signingkey ~/.ssh/<key>.pub
See https://docs.github.com/authentication/managing-commit-signature-verification`)
	}
	if format, _ := git("config", "--get", "gpg.format"); format == "ssh" {
		return checkSSHAllowedSigners(key)
	}
	return nil
}

// expandHome expands a leading ~/ to the home directory.
func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}

// sshPublicKey returns "<type> <base64>" of the SSH signing key: user.signingkey is a literal key ("key::..."), a
// public key file, or a private key file whose public key is next to it (.pub).
func sshPublicKey(signingKey string) (string, error) {
	content, isLiteral := strings.CutPrefix(signingKey, "key::")
	if !isLiteral {
		path := expandHome(signingKey)
		data, err := os.ReadFile(path)
		if err == nil && !strings.HasPrefix(strings.TrimSpace(string(data)), "-----BEGIN") {
			content = string(data)
		} else if pub, pubErr := os.ReadFile(path + ".pub"); pubErr == nil {
			content = string(pub)
		} else {
			return "", fmt.Errorf("unable to read the SSH signing key %s (user.signingkey)", signingKey)
		}
	}
	fields := strings.Fields(content)
	if len(fields) < 2 {
		return "", fmt.Errorf("unable to read the SSH signing key %s (user.signingkey)", signingKey)
	}
	return fields[0] + " " + fields[1], nil
}

// checkSSHAllowedSigners fails when git can't verify SSH signatures locally: `git tag --verify` needs the signing key
// in the file named by gpg.ssh.allowedSignersFile. Checked before signing, so no tag is left behind.
func checkSSHAllowedSigners(signingKey string) error {
	publicKey, err := sshPublicKey(signingKey)
	if err != nil {
		return err
	}
	setup := `Add your signing key to an allowed signers file, e.g.:
  echo "$(git config user.email) $(cat ~/.ssh/<key>.pub)" >> ~/.ssh/allowed_signers
  git config --global gpg.ssh.allowedSignersFile ~/.ssh/allowed_signers`
	file, _ := git("config", "--get", "gpg.ssh.allowedSignersFile")
	if file == "" {
		return fmt.Errorf("git signs with SSH but gpg.ssh.allowedSignersFile is not set, so the signature can't be verified locally. %s", setup)
	}
	data, err := os.ReadFile(expandHome(file))
	if err != nil {
		return fmt.Errorf("unable to read %s (gpg.ssh.allowedSignersFile): %w. %s", file, err, setup)
	}
	if !strings.Contains(string(data), publicKey) {
		return fmt.Errorf("the SSH signing key is not in %s (gpg.ssh.allowedSignersFile), so the signature can't be verified locally. %s", file, setup)
	}
	return nil
}

// tagRelease creates the signed tag of v on the commit that merged its release PR, after running the CI checks
// (except the GitHub signature verification). It never pushes.
func tagRelease(files versionFiles, v Version, remote string, repo string) error {
	if err := checkSigningConfig(); err != nil {
		return err
	}
	fmt.Printf(">> Fetching %s/%s and the tags\n", remote, v.ReleaseBranch())
	fetchReleaseBranch(v, remote)
	if _, err := git("fetch", "--quiet", "--tags", remote); err != nil {
		return err
	}
	if err := checkTagAbsent(v.Tag(), remote); err != nil {
		return err
	}
	commit, err := findReleaseCommit(v, remote)
	if err != nil {
		return err
	}
	if errs := verifyCommit(files, v, commit, remote); len(errs) > 0 {
		return fmt.Errorf("commit %s can't be tagged %s:\n  - %w", commit, v.Tag(), joinErrors(errs))
	}
	fmt.Printf(">> Signing %s on %s\n", v.Tag(), commit)
	if _, err := git("tag", "--sign", "--message", "Release "+v.Tag(), v.Tag(), commit); err != nil {
		return err
	}
	if _, err := git("tag", "--verify", v.Tag()); err != nil {
		// The tag isn't pushed yet: remove it, so that a retry isn't refused because it already exists.
		if _, delErr := git("tag", "--delete", v.Tag()); delErr != nil {
			return fmt.Errorf("the signature of %s can't be verified locally (%w), and the tag can't be deleted, run `git tag -d %s`: %v", v.Tag(), err, v.Tag(), delErr)
		}
		return fmt.Errorf("the signature of %s can't be verified locally, the tag was deleted: %w", v.Tag(), err)
	}
	fmt.Print(releaseInstructions(v, remote, repo))
	return nil
}

// releaseInstructions tells the maintainer how to publish a signed tag: push it, then run the release workflow from
// the default branch with the tag as input. A tag push alone publishes nothing.
func releaseInstructions(v Version, remote string, repo string) string {
	return fmt.Sprintf(`
%[1]s is signed and verified locally. To publish it:

1. Push the tag:

     git push %[2]s %[1]s

2. Run the release workflow from the default branch with the tag as input, either in
   https://github.com/%[3]s/actions/workflows/release.yml (Run workflow, tag %[1]s), or with:

     gh workflow run release.yml --repo %[3]s --field tag=%[1]s
`, v.Tag(), remote, repo)
}
