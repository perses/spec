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
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// This file handles the release PR: its title, the versions the release cut accepts, and the release-review check (an
// approval from someone other than the maintainer named in its Release-Cut-By trailer).

// releaseCutByTrailer names, in the release commit, the maintainer who ran the release cut.
const releaseCutByTrailer = "Release-Cut-By:"

// releasePRTitlePrefix starts the title of every release PR.
const releasePRTitlePrefix = "[IGNORE] Prepare release "

// releasePRTitle returns the title of the release PR of v, which is also the subject of its commit once squashed.
func releasePRTitle(v Version) string {
	return releasePRTitlePrefix + v.Tag()
}

// isReleaseCommitSubject reports whether subject is the squash commit of the release PR of v, with or without the
// " (#<number>)" suffix added by GitHub.
func isReleaseCommitSubject(subject string, v Version) bool {
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(releasePRTitle(v)) + `( \(#\d+\))?$`)
	return re.MatchString(subject)
}

// checkCut validates the version requested to the release cut: it must be newer than every existing release tag, and a
// beta when betasOnly is set (release candidates and final releases need a release branch).
func checkCut(version string, existingTags []string, betasOnly bool) (Version, error) {
	v, err := ParseVersion(version)
	if err != nil {
		return Version{}, err
	}
	if betasOnly && !v.IsBeta() {
		return Version{}, fmt.Errorf("%s: only beta versions (X.Y.Z-beta.N) can be cut for now, release candidates and final releases need a release branch, which isn't supported yet", v)
	}
	if latest, ok := LatestTag(existingTags); ok && v.Compare(latest) <= 0 {
		return Version{}, fmt.Errorf("%s is not newer than the latest release %s", v, latest.Tag())
	}
	return v, nil
}

// releaseCutBy returns the login of the last Release-Cut-By trailer of a commit message, or "".
func releaseCutBy(message string) string {
	login := ""
	for line := range strings.SplitSeq(message, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), releaseCutByTrailer); ok {
			login = strings.TrimSpace(value)
		}
	}
	return login
}

type review struct {
	User     string
	State    string
	CommitID string
}

// reviewInput is what the release-review check needs to know about the event.
type reviewInput struct {
	Event   string
	Title   string
	HeadSHA string
	// CommitMessages are the messages of every commit of the pull request.
	CommitMessages []string
	// Reviews in chronological order.
	Reviews []review
	// Permissions maps the lower-case login of each approver to its permission on the repository (admin, maintain,
	// write, triage, read or none), as returned by the GitHub API.
	Permissions map[string]string
}

// canApprove reports whether a repository permission lets a user approve a release PR: Write, Maintain or Admin, as
// required by the review rules of the repository. The GitHub API reports the Maintain role as "write".
func canApprove(permission string) bool {
	switch permission {
	case "admin", "maintain", "write":
		return true
	default:
		return false
	}
}

// evaluateReleaseReview decides the release-review check: a release PR needs an approval of its head commit from a
// user with write access other than the maintainer who ran the cut. Every other PR, and the merge queue, passes.
func evaluateReleaseReview(in reviewInput) (bool, string) {
	if in.Event == "merge_group" {
		return true, "merge queue: the release review is checked on the pull request"
	}
	if !strings.HasPrefix(in.Title, releasePRTitlePrefix) {
		return true, "not a release PR"
	}
	// Every maintainer named by a Release-Cut-By trailer of the pull request is a cut author: a fixup commit without
	// the trailer doesn't clear them, and a trailer naming someone else only adds to them.
	var cutAuthors []string
	for _, message := range in.CommitMessages {
		if login := releaseCutBy(message); login != "" && !slices.ContainsFunc(cutAuthors, func(a string) bool { return strings.EqualFold(a, login) }) {
			cutAuthors = append(cutAuthors, login)
		}
	}
	if len(cutAuthors) == 0 {
		return false, fmt.Sprintf("release PR without a %s trailer: release PRs must be opened by the Release cut workflow", releaseCutByTrailer)
	}
	cutBy := strings.Join(cutAuthors, ", @")
	isCutAuthor := func(user string) bool {
		return slices.ContainsFunc(cutAuthors, func(a string) bool { return strings.EqualFold(a, user) })
	}
	// The latest review state of each user counts; a comment doesn't change it.
	type latest struct {
		state    string
		commitID string
	}
	states := map[string]latest{}
	var order []string
	for _, r := range in.Reviews {
		user := strings.ToLower(r.User)
		if r.State == "COMMENTED" || r.State == "PENDING" {
			continue
		}
		if _, ok := states[user]; !ok {
			order = append(order, r.User)
		}
		states[user] = latest{state: r.State, commitID: r.CommitID}
	}
	for _, user := range order {
		s := states[strings.ToLower(user)]
		if s.state == "APPROVED" && s.commitID == in.HeadSHA && !isCutAuthor(user) &&
			canApprove(in.Permissions[strings.ToLower(user)]) {
			return true, fmt.Sprintf("approved by @%s, release cut by @%s", user, cutBy)
		}
	}
	return false, fmt.Sprintf("this release PR needs an approval on its latest commit from someone with write access other than @%s (who ran the release cut)", cutBy)
}

// loadReviewInput reads, from the GitHub API, what the release-review check needs about a pull request.
func loadReviewInput(repo string, pr string) (reviewInput, error) {
	var in reviewInput
	prJSON, err := run("", "gh", "api", fmt.Sprintf("repos/%s/pulls/%s", repo, pr))
	if err != nil {
		return in, err
	}
	var pull struct {
		Title string `json:"title"`
		Head  struct {
			SHA string `json:"sha"`
		} `json:"head"`
	}
	if err := json.Unmarshal([]byte(prJSON), &pull); err != nil {
		return in, fmt.Errorf("unable to read the pull request: %w", err)
	}
	in.Title, in.HeadSHA = pull.Title, pull.Head.SHA
	if !strings.HasPrefix(in.Title, releasePRTitlePrefix) {
		return in, nil
	}
	commitsJSON, err := run("", "gh", "api", "--paginate", "--slurp", fmt.Sprintf("repos/%s/pulls/%s/commits", repo, pr))
	if err != nil {
		return in, err
	}
	var commitPages [][]struct {
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
	}
	if err := json.Unmarshal([]byte(commitsJSON), &commitPages); err != nil {
		return in, fmt.Errorf("unable to read the commits of the pull request: %w", err)
	}
	for _, page := range commitPages {
		for _, c := range page {
			in.CommitMessages = append(in.CommitMessages, c.Commit.Message)
		}
	}
	reviewsJSON, err := run("", "gh", "api", "--paginate", "--slurp", fmt.Sprintf("repos/%s/pulls/%s/reviews", repo, pr))
	if err != nil {
		return in, err
	}
	var pages [][]struct {
		User struct {
			Login string `json:"login"`
		} `json:"user"`
		State    string `json:"state"`
		CommitID string `json:"commit_id"`
	}
	if err := json.Unmarshal([]byte(reviewsJSON), &pages); err != nil {
		return in, fmt.Errorf("unable to read the reviews: %w", err)
	}
	in.Permissions = map[string]string{}
	for _, page := range pages {
		for _, r := range page {
			in.Reviews = append(in.Reviews, review{User: r.User.Login, State: r.State, CommitID: r.CommitID})
			login := strings.ToLower(r.User.Login)
			if _, known := in.Permissions[login]; known || r.State != "APPROVED" {
				continue
			}
			permissionJSON, err := run("", "gh", "api", fmt.Sprintf("repos/%s/collaborators/%s/permission", repo, r.User.Login))
			if err != nil {
				return in, fmt.Errorf("unable to read the permission of @%s: %w", r.User.Login, err)
			}
			permission, err := parseCollaboratorPermission([]byte(permissionJSON))
			if err != nil {
				return in, err
			}
			in.Permissions[login] = permission
		}
	}
	return in, nil
}

// parseCollaboratorPermission reads the response of GET repos/{repo}/collaborators/{user}/permission.
func parseCollaboratorPermission(data []byte) (string, error) {
	var permission struct {
		Permission string `json:"permission"`
	}
	if err := json.Unmarshal(data, &permission); err != nil {
		return "", fmt.Errorf("unable to read the permission: %w", err)
	}
	return permission.Permission, nil
}

// releaseReview runs the release-review check for an event, reading the pull request from the GitHub API.
func releaseReview(event string, repo string, pr string) error {
	in := reviewInput{Event: event}
	if event != "merge_group" {
		if pr == "" {
			return fmt.Errorf("--pr is required for the event %q", event)
		}
		loaded, err := loadReviewInput(repo, pr)
		if err != nil {
			return err
		}
		loaded.Event = event
		in = loaded
	}
	pass, msg := evaluateReleaseReview(in)
	fmt.Println(msg)
	if !pass {
		return fmt.Errorf("release review: %s", msg)
	}
	return nil
}
