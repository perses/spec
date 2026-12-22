Dashboard and Datasource specification
======================================

This repository contains the specifications for the Perses dashboard and datasource formats. These specifications are
provided in different languages to facilitate their use in various contexts.

As Perses has a plugin oriented architecture, these specifications are partial as they only cover the core features of
the dashboard and datasource formats. Plugin authors are expected to extend these specifications with their own custom
fields as needed.

See the [plugins repository](https://github.com/perses/plugins) if you would like to see the different plugins provided
by the Perses team and the community.

Testing local spec changes in shared and perses
-----------------------------------------------

`scripts/link-local/link-local.sh` links this checkout into sibling `shared` and `perses` checkouts, to test a spec
change before releasing it:

- npm: `@perses-dev/spec` points to `file:<spec>/ts` (`shared` workspaces and `perses/ui/app`).
- Go: `replace github.com/perses/spec => <spec>` in `perses/go.mod` and the nested modules building perses.
- CUE: `cue.mod/local-module.cue` replaces `github.com/perses/spec/cue@v0` in `perses/cue` and
  `perses/internal/test/dac`.

Modified files are backed up in each target's `.git` directory and restored by `unlink`; changes made to them while
linked (e.g. a new Go or npm dependency) are kept. Requires `git`, `jq`, `npm`,
`go` and `cue` >= v0.17.1. Run from this checkout:

```bash
./scripts/link-local/link-local.sh link      # or --shared [path] / --perses [path]
(cd ../shared && npm run build && ./scripts/link-with-perses/link-with-perses.sh link --perses)

(cd ../perses && ./scripts/api_backend_dev.sh)          # terminal 1
(cd ../perses/ui/app && npm run start:shared)           # terminal 2

./scripts/link-local/link-local.sh status

# Unlink in reverse order
(cd ../shared && ./scripts/link-with-perses/link-with-perses.sh unlink --perses)
./scripts/link-local/link-local.sh unlink
```

Linked packages use their build output, so after a change:

- spec TS: `npm run build` in `ts`, then restart the dev server (`status` warns when `ts/dist` is stale).
- shared: `npm run build` in `shared` for perses type-checks and tests (the dev server reads the sources).
- Go code or `perses/dev/data`: restart the backend. CUE: nothing to do.

Never commit while linked: `./scripts/link-local/link-local.sh check` fails when a link is present.

## Generating CUE schemas

Run `make cue-gen` with CUE v0.18.0 after changing Go types or generation settings. CUE generation updates schemas
from the Go types without changing the module’s declared language version; handwritten patches preserve validation
and wire-format rules that generation cannot express. Run `make cue-eval cue-test` to validate the schemas.

The schemas reject malformed JSON references, conflicting HTTP header rules, and SQL driver configurations that the Go
validators also reject.
