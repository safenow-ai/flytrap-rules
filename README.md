<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-dark.svg">
    <img alt="Flytrap rules: managed rules, signed and updated daily." src="docs/assets/banner-light.svg" width="100%">
  </picture>
</p>

# flytrap-rules

The managed rules for [Flytrap](https://github.com/safenow-ai/flytrap): the rules feed every Flytrap
install checks once a day. Flytrap verifies each release against a public key built into the binary
before it uses it.

- `rules/`: one rule per file, `FT-<4 digits>.yaml`. The format is in Flytrap's
  [docs/rules.md](https://github.com/safenow-ai/flytrap/blob/main/docs/rules.md).
- `packs/`: data the gateway uses next to the rules (virtual decoy routes).
- `CHANGELOG.md`: one section per release, `## YYYY.MM.DD.N`. The release notes and the changelog
  excerpt in `latest.json` come from it.
- `MIN_FLYTRAP`: the oldest Flytrap version that can load this ruleset.
- `scripts/build-bundle`: validates the rules and builds, signs and describes a release.

## Rules for rules

- Every rule has tests: at least one request it must match (`match: true`) and one benign request it
  must not (`match: false`). `flytrap rules test rules/` runs them.
- New rules ship with `mode: log`. A later release promotes a rule to `enforce` once its hits look
  right. The build refuses a new rule in enforce mode. The one exception is the feed's first release
  (`build-bundle build --initial`), the baseline every install starts from.
- Changing a rule means bumping its `version`. The build refuses a changed file with the same
  version.
- Managed rules never default to `action: block`; blocking is something an operator turns on.
- Keep expressions cheap: literal patterns (`ua_matches`, `path_in`, `header_matches`, `matches` with
  a literal) rather than loops. Flytrap's budget is 1 ms at p99 for 200 rules.
- Never write a rule that acts on the client's machine or reaches out to it. Flytrap observes,
  misdirects, delays and (when an operator opts in) blocks traffic to the operator's own app.

## Checking a change

```sh
go install github.com/safenow-ai/flytrap/cmd/flytrap@latest
flytrap rules test rules/
go run ./scripts/build-bundle build --version 2026.12.19.1 --out dist   # unsigned without FEED_SIGNING_KEY
```

To try a ruleset with a local Flytrap, copy rule files into `$FLYTRAP_HOME/rules/custom/` with `C-`
IDs; custom rules load without a signature.

## Releases

Every push to `main` that changes `rules/`, `packs/`, `CHANGELOG.md` or `MIN_FLYTRAP` runs
`.github/workflows/release.yml`, which:

1. runs `flytrap rules test rules/` with the Flytrap version in the workflow;
2. downloads the previous release's bundle, so the build can check the rollout rules against it;
3. builds `bundle-<version>.tar.gz` (`version` is today's date and the next free `N`), signs it with
   the `FEED_SIGNING_KEY` secret and writes `latest.json`;
4. verifies the signature with the public key in the workflow;
5. publishes a GitHub release `<version>` with the bundle, the signature, `manifest.json` and
   `latest.json`, marked as the latest release.

Flytrap reads `https://github.com/safenow-ai/flytrap-rules/releases/latest/download/latest.json`.
Nothing is committed back to the repository (this repository is published from the SafeNow monorepo
and does not take direct commits).

The bundle format: `manifest.json` (`version`, `min_flytrap`, `released_at`, and each rule and pack
file with its sha256), then the files, in a gzip tarball written deterministically (sorted, mode
0644, zero timestamps). The signature is ed25519 over the tarball's sha256, base64-encoded.

### The signing key

The private key exists only as the `FEED_SIGNING_KEY` secret of this repository (base64 of the
32-byte ed25519 seed). Its public key is built into Flytrap (`internal/feed/setup.go`,
`BuiltinKeys`) and set as `FEED_PUBLIC_KEY` in the release workflow.

To create a key: `go run ./scripts/build-bundle keygen --out signing.key`, store the file's content
as the secret, put the printed public key into Flytrap and the workflow, then delete the file. To
rotate: add the new public key to Flytrap and release it, switch the secret, and remove the old key
from Flytrap a release later.

### The embedded ruleset

Each Flytrap release embeds the newest feed release (`rules/baseline.tar.gz` and its `.sig` in the
Flytrap repository), so installs work offline. Before a Flytrap release, copy
`bundle-<version>.tar.gz` and `bundle-<version>.tar.gz.sig` from the latest release here into
Flytrap's `rules/` as `baseline.tar.gz` and `baseline.tar.gz.sig`.

## License

Apache-2.0. See [LICENSE](LICENSE).

<p align="center"><img src="docs/assets/logo.svg" width="56" alt=""></p>
