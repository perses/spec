# Releases

This page describes how to release `perses/spec`. A release publishes:

- the npm package `@perses-dev/spec`
- the CUE module `github.com/perses/spec/cue`
- the Go module `github.com/perses/spec`

A release takes three gates:

1. **Cut**: run the `release-cut` workflow. It opens the release pull request.
2. **Review**: a maintainer other than the one who ran the cut approves the pull request, and it is merged.
3. **Tag**: a maintainer creates a signed tag on the merged commit, pushes it, and runs the `release` workflow with that tag. The workflow verifies the tag before publishing anything.

> [!IMPORTANT]
> Only **beta** versions (`X.Y.Z-beta.N`) can be released for now. They are released from `main`. Release candidates
> and final releases will be released from a `release/vX.Y` branch, which isn't set up yet.

> [!WARNING]
> Don't create releases in the GitHub UI anymore. It creates an unsigned tag, which CI rejects: nothing is published,
> and since release tags can't be deleted or moved, that version number is lost.

## Prerequisites

To tag a release (step 3) you need:

- A GPG or SSH signing key, [registered on your GitHub account](https://docs.github.com/authentication/managing-commit-signature-verification)
  and configured in git:
  - GPG: `git config --global user.signingkey <key id>`
  - SSH: `git config --global gpg.format ssh` and `git config --global user.signingkey ~/.ssh/<key>.pub`, plus an
    allowed signers file so that git can verify the signature locally (`make tag` checks it before signing):
    ```bash
    echo "$(git config user.email) $(cat ~/.ssh/<key>.pub)" >> ~/.ssh/allowed_signers
    git config --global gpg.ssh.allowedSignersFile ~/.ssh/allowed_signers
    ```
- A clone of `perses/spec` with a remote pointing to it. The commands below use `origin`; pass `remote=<name>` to the make targets if yours is named differently.
- The Go version of [go.mod](./go.mod).

Steps 1 and 2 only need the GitHub UI.

## 1. Cut the release

In **Actions > release-cut > Run workflow**, keep the branch `main` and enter the version, e.g. `0.4.0-beta.3`.

The workflow checks that the version is a beta newer than every release, sets it in `ts/package.json` and `ts/package-lock.json`, and opens the pull request `[IGNORE] Prepare release v<version>` against `main`. Its description is a preview of the release notes: the pull requests merged since the previous release, grouped by the category in brackets in their title (`[SECURITY]`, `[FEATURE]`, `[ENHANCEMENT]`, `[BUGFIX]`, `[BREAKINGCHANGE]`, `[DOC]`). Set the category in the title before merging a pull request: renaming it after the merge doesn't change the notes. Pull requests titled `[IGNORE] ...`, merge and release commits, and uncategorized dependency bumps are left out; other uncategorized pull requests are listed under "Uncategorized": categorize or remove them by editing the GitHub release once it is published.

Running the cut again for the same version updates the same pull request on top of the latest `main`.

## 2. Review and merge

A maintainer **other than the one who ran the cut** approves the pull request: the `release-review` check fails until then. It is merged through the merge queue like any other pull request. Nothing is published yet.

To fix something in the release (e.g. the version files), push to the pull request branch: a new approval is then needed. The release notes can't be edited in the pull request: they are generated again from the git history when the release is published. To fix an entry, edit the GitHub release once it is published.

## 3. Tag the release

Once the pull request is merged:

```bash
make tag version=<version>
```

`make tag`:

- fetches `main` and the tags (no need to pull first);
- finds the commit that merged `[IGNORE] Prepare release v<version>` (later commits on `main` are not included);
- runs the same checks as CI: version format, commit on `main`, version files matching, tag not existing yet;
- creates the signed tag `v<version>` and verifies its signature locally.

It never pushes. Push the tag with the command it prints:

```bash
git push origin v<version>
```

## 4. Publish

Pushing the tag publishes nothing. Run the [release workflow](./.github/workflows/release.yml) from `main` with the tag:
in **Actions > release > Run workflow**, keep the branch `main` and enter the tag (e.g. `v0.4.0-beta.3`), or run the
command printed by `make tag`:

```bash
gh workflow run release.yml --repo perses/spec --field tag=v<version>
```

The release workflow always runs from `main`, never from the tagged commit, so the code that verifies and publishes a tag
is always the reviewed one:

1. `verify tag` checks that GitHub verified the tag signature, that the tagged commit is on `main`, and that the version files match. If it fails, nothing is published: fix the cause and release the next version.
2. The verified commit is built, and the npm package and the CUE module are published in the `release` environment, which only accepts deployments from `main`. Betas get the npm dist-tag `next`; `latest` only moves forward (see `make npm-dist-tag`).
3. The GitHub release is created with the release notes, marked as a prerelease for betas.

If a publication job fails, use **Re-run failed jobs** on the workflow run: the jobs that already succeeded don't run again.

## Fallback: prepare the release pull request by hand

If the `release-cut` workflow is unavailable, open the release pull request yourself, then continue with steps 2 to 4:

```bash
git fetch origin
git switch -c release-v<version> origin/main
make release-bump version=<version>        # e.g. version=0.4.0-beta.3
git commit -am "[IGNORE] Prepare release v<version>" -m "Release-Cut-By: <your GitHub login>"
git push origin release-v<version>
```

Its title must be exactly `[IGNORE] Prepare release v<version>`: `make tag` looks for the merged commit by this title.
The `Release-Cut-By` trailer is required by the `release-review` check, which then expects an approval from someone else, as for a cut made by the workflow.

## Reference

| Command                                                  | Does                                                                               |
| -------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `make check-cut version=<version>`                       | checks that `<version>` can be cut: a beta newer than every release                |
| `make release-bump version=<version>`                    | sets the version in `ts/package.json` and `ts/package-lock.json`                  |
| `make release-notes version=<version> [commit=<commit>]` | prints the release notes of `<version>` released at `<commit>` (default `HEAD`)    |
| `make tag version=<version> [remote=<remote>]`           | creates the signed tag on the release commit, after the CI checks; never pushes    |
| `make verify-tag tag=v<version> [ci=true]`               | verifies an existing tag; `ci=true` also checks the GitHub-verified signature (CI) |
| `make npm-dist-tag version=<version>`                    | prints the npm dist-tag the release gets: `next`, `latest` or `latest-X.Y`         |
| `make release-review event=<event> pr=<number>`          | the `release-review` check (CI)                                                    |
