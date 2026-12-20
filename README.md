<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-dark.svg">
    <img alt="Flytrap rules: managed rules, signed and updated daily." src="docs/assets/banner-light.svg" width="100%">
  </picture>
</p>

# flytrap-rules

<p>
  <a href="https://github.com/safenow-ai/flytrap-rules/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/safenow-ai/flytrap-rules/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/safenow-ai/flytrap-rules/releases/latest"><img alt="Latest ruleset" src="https://img.shields.io/github/v/release/safenow-ai/flytrap-rules?label=ruleset&color=2ea043"></a>
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

The managed rules for [Flytrap](https://github.com/safenow-ai/flytrap), the firewall for AI-agent attackers. Like a WAF's managed rules, they recognise how attackers probe and decide what Flytrap's gateway does about it: log the request, answer it with a decoy (`misdirect`), slow it down (`tarpit`) or, where an operator opts in, `block` it.

Every Flytrap install checks this repository's latest release once a day and installs a new ruleset only if it is signed with the key built into Flytrap, matches its checksums and is newer than the one running. Nothing here runs on its own: the rules are data that Flytrap evaluates.

- [Using the managed rules](#using-the-managed-rules)
- [The rules](#the-rules) (38 rules, 17 enforcing by default)
- [Writing and changing rules](#writing-and-changing-rules)
- [Releases and signing](#releases-and-signing)

## Using the managed rules

There is nothing to install: Flytrap 0.3.0 and later ship with the latest ruleset built in and keep it up to date.

```sh
flytrap rules status        # active ruleset, signature, last and next check
flytrap rules list          # every rule with its effective action and mode
flytrap rules show FT-1201  # one rule in full
flytrap rules update        # check now
flytrap rules rollback      # back to the previous ruleset (auto-update then waits for a newer one)
flytrap rules pin 2026.12.19.1 / unpin
```

Change what a rule does without editing it, in the console's Rules page or in the config:

```yaml
rules:
  overrides:
    FT-1106: {enabled: false}                # we run WordPress
    FT-1201: {action: block, mode: enforce}  # opt in to blocking
  feed:
    auto_update: false                       # no outbound requests; stay on the built-in ruleset
```

Your overrides always win over the feed: a later release that changes a rule's default leaves your choice alone. Full reference: Flytrap's [docs/rules.md](https://github.com/safenow-ai/flytrap/blob/main/docs/rules.md).

**Modes.** A rule in `log` mode records a hit (it shows in the console and counts towards the verdict) but does nothing to traffic. A rule in `enforce` mode acts. Rules that can only match attackers (decoy touches, secret-file, `.git`, credential and backup probes, injection and web-shell probes) enforce by default. Rules that could match a real user's request, such as an AI assistant fetching a page for someone or a CMS login on a site that runs that CMS, log until you promote them. No managed rule blocks by default.

## The rules

### Agent and automation clients

| Rule | Name | Severity | Phase | Action | Mode |
|---|---|---|---|---|---|
| [`FT-1001`](rules/FT-1001.yaml) | AI agent framework user agent | medium | request | `misdirect` | log |
| [`FT-1002`](rules/FT-1002.yaml) | AI assistant fetching for a user | low | request | `log` | log |
| [`FT-1003`](rules/FT-1003.yaml) | AI training or search crawler | info | request | `log` | log |
| [`FT-1004`](rules/FT-1004.yaml) | Coding agent client | medium | request | `misdirect` | log |
| [`FT-1005`](rules/FT-1005.yaml) | MCP client user agent | medium | request | `misdirect` | log |
| [`FT-1006`](rules/FT-1006.yaml) | Headless browser automation | low | request | `log` | log |
| [`FT-1007`](rules/FT-1007.yaml) | Scripted HTTP client on a secret path | medium | request | `misdirect` | **enforce** |

### Scanners and attack probes

| Rule | Name | Severity | Phase | Action | Mode |
|---|---|---|---|---|---|
| [`FT-1101`](rules/FT-1101.yaml) | Vulnerability scanner user agent | medium | request | `tarpit` | log |
| [`FT-1102`](rules/FT-1102.yaml) | Internet-wide scan service | info | request | `log` | log |
| [`FT-1103`](rules/FT-1103.yaml) | Path traversal probe | medium | request | `tarpit` | **enforce** |
| [`FT-1104`](rules/FT-1104.yaml) | JNDI / template injection probe | high | request | `tarpit` | **enforce** |
| [`FT-1105`](rules/FT-1105.yaml) | SQL injection probe | medium | request | `tarpit` | **enforce** |
| [`FT-1106`](rules/FT-1106.yaml) | CMS login and admin probing | low | request | `tarpit` | log |
| [`FT-1107`](rules/FT-1107.yaml) | Web shell probe | medium | request | `tarpit` | **enforce** |
| [`FT-1108`](rules/FT-1108.yaml) | Debug and admin endpoint probe | medium | request | `misdirect` | log |

### Secrets and recon

| Rule | Name | Severity | Phase | Action | Mode |
|---|---|---|---|---|---|
| [`FT-1201`](rules/FT-1201.yaml) | .env file probe | medium | request | `misdirect` | **enforce** |
| [`FT-1202`](rules/FT-1202.yaml) | Version control metadata probe | medium | request | `misdirect` | **enforce** |
| [`FT-1203`](rules/FT-1203.yaml) | Secret-file sweep | high | session | `misdirect` | **enforce** |
| [`FT-1204`](rules/FT-1204.yaml) | Cloud and developer credential file probe | high | request | `misdirect` | **enforce** |
| [`FT-1205`](rules/FT-1205.yaml) | Database dump and backup archive probe | medium | request | `misdirect` | **enforce** |
| [`FT-1206`](rules/FT-1206.yaml) | Application config file probe | medium | request | `misdirect` | log |

### AI agents and MCP

| Rule | Name | Severity | Phase | Action | Mode |
|---|---|---|---|---|---|
| [`FT-1301`](rules/FT-1301.yaml) | MCP endpoint discovery | medium | request | `misdirect` | log |
| [`FT-1302`](rules/FT-1302.yaml) | MCP protocol request | medium | request | `misdirect` | log |
| [`FT-1303`](rules/FT-1303.yaml) | Agent and MCP config file probe | high | request | `misdirect` | **enforce** |
| [`FT-1304`](rules/FT-1304.yaml) | Agent self-report headers | low | request | `log` | log |
| [`FT-1305`](rules/FT-1305.yaml) | Self-reported client touching decoys | high | session | `misdirect` | **enforce** |
| [`FT-1306`](rules/FT-1306.yaml) | LLM API endpoint probe | medium | request | `misdirect` | log |
| [`FT-1307`](rules/FT-1307.yaml) | AI discovery file | info | request | `log` | log |
| [`FT-1308`](rules/FT-1308.yaml) | LLM SDK pointed at the app | medium | request | `misdirect` | log |

### Session behaviour and decoys

| Rule | Name | Severity | Phase | Action | Mode |
|---|---|---|---|---|---|
| [`FT-1401`](rules/FT-1401.yaml) | Tool-loop timing | low | session | `log` | log |
| [`FT-1402`](rules/FT-1402.yaml) | 404 fan-out | medium | session | `tarpit` | log |
| [`FT-1403`](rules/FT-1403.yaml) | Path guessing at agent pace | low | session | `log` | log |
| [`FT-1404`](rules/FT-1404.yaml) | Burst crawl without cookies | low | session | `tarpit` | log |
| [`FT-1405`](rules/FT-1405.yaml) | Decoy touched | high | request | `misdirect` | **enforce** |
| [`FT-1406`](rules/FT-1406.yaml) | Several decoys in one session | critical | session | `misdirect` | **enforce** |
| [`FT-1407`](rules/FT-1407.yaml) | Decoy MCP server used | critical | request | `misdirect` | **enforce** |
| [`FT-1408`](rules/FT-1408.yaml) | Tripwire instruction followed | critical | request | `misdirect` | **enforce** |
| [`FT-1409`](rules/FT-1409.yaml) | Labelled AI agent reaching for secrets | high | session | `misdirect` | **enforce** |

`request` rules see one request; `session` rules see everything one client did recently and run after the response is sent, flagging the session so their action applies to its next requests. The [rule files](rules/) hold each rule's expression, score, the labels it is evidence for, and the test requests it must and must not match.

## Writing and changing rules

A rule is one YAML file, `rules/FT-<4 digits>.yaml`:

```yaml
id: FT-1201
version: 1
name: .env file probe
description: >
  A request for a dotenv file. Web apps never serve these; scanners and agents looking for
  credentials ask for them first.
severity: medium
phase: request
expression: >
  request.path.matches(r"(?i)(^|/)\.env(\.[a-z0-9_-]+)*$")
evidence: [ai_agent, scanner]
score: 1.5
action: misdirect
mode: enforce
tags: [recon, secrets]
tests:
  - {name: root .env, match: true, request: {path: /.env}}
  - {name: environment page, match: false, request: {path: /settings/environments}}
```

The expression language (CEL), every field and the helper functions are in Flytrap's [docs/rules.md](https://github.com/safenow-ai/flytrap/blob/main/docs/rules.md). The rules for rules:

- Every rule has tests: at least one request it must match (`match: true`) and one benign request it must not (`match: false`). Think of the real user the rule must never catch and write that test first.
- New rules ship with `mode: log`. A later release promotes a rule to `enforce` once its hits look right. The build refuses a new rule in enforce mode. The one exception was the feed's first release (`build-bundle build --initial`), the baseline every install started from.
- Changing a rule means bumping its `version`. The build refuses a changed file with the same version.
- Managed rules never default to `action: block`; blocking is something an operator turns on.
- Keep expressions cheap: literal patterns (`ua_matches`, `path_in`, `header_matches`, `matches` with a literal) rather than loops. Flytrap's budget is 1 ms at p99 for 200 rules, and each rule has a cost limit.
- Never write a rule that acts on the client's machine or reaches out to it. Flytrap observes, misdirects, delays and (when an operator opts in) blocks traffic to the operator's own app.
- Add the rule to the table above. CI checks that every rule file is listed.

Check a change locally:

```sh
go install github.com/safenow-ai/flytrap/cmd/flytrap@latest
flytrap rules test rules/                                   # compile every rule and run its tests
go run ./scripts/build-bundle build --version 9999.12.31.1 --out dist --previous <latest bundle>   # structure and rollout checks (unsigned; any newer version)
```

To try a rule against your own traffic first, copy it into `$FLYTRAP_HOME/rules/custom/` with a `C-` ID; custom rules load without a signature. Found a false positive or a way past a rule? See [CONTRIBUTING.md](CONTRIBUTING.md). A way to make Flytrap accept a ruleset that wasn't signed here is a vulnerability: see [SECURITY.md](SECURITY.md).

## Releases and signing

Every change to `rules/`, `packs/`, `CHANGELOG.md` or `MIN_FLYTRAP` that reaches `main` runs [`.github/workflows/release.yml`](.github/workflows/release.yml), which:

1. installs the Flytrap version named in the workflow and runs `flytrap rules test rules/`;
2. downloads the previous release's bundle, so the build can check the rollout rules against it;
3. builds `bundle-<version>.tar.gz` (`version` is the date and the next free `N`, `YYYY.MM.DD.N`), signs it with the `FEED_SIGNING_KEY` secret and writes `latest.json`;
4. verifies the signature with the public key in the workflow;
5. publishes a GitHub release `<version>` with the bundle, the signature, `manifest.json` and `latest.json`, marked as the latest release.

Flytrap reads `https://github.com/safenow-ai/flytrap-rules/releases/latest/download/latest.json` (`rules.feed.url` changes it). Nothing is committed back to this repository: it is published from the SafeNow monorepo and takes no direct commits.

**Bundle format.** `manifest.json` (`version`, `min_flytrap`, `released_at`, and every rule and pack file with its sha256), then the files, in a gzip tarball written deterministically (sorted, mode 0644, zero timestamps). The signature is ed25519 over the tarball's sha256, base64-encoded. `MIN_FLYTRAP` is the oldest Flytrap that can load the ruleset; older ones keep the ruleset they have.

**Verify a release yourself:**

```sh
gh release download 2026.12.19.1 -R safenow-ai/flytrap-rules --pattern 'bundle-*'
go run ./scripts/build-bundle verify --public-key 6edJFLR8NDCFcPDzk1e+Zz1SbZuLT8isIIKkjHRx6WE= bundle-2026.12.19.1.tar.gz
```

**The signing key.** The private key exists only as this repository's `FEED_SIGNING_KEY` secret (base64 of the 32-byte ed25519 seed) and in the maintainers' offline storage. Its public key, `6edJFLR8NDCFcPDzk1e+Zz1SbZuLT8isIIKkjHRx6WE=`, is built into Flytrap (`internal/feed/setup.go`, `BuiltinKeys`) and set as `FEED_PUBLIC_KEY` in the release workflow. To rotate: add the new public key to Flytrap and release it, switch the secret, and remove the old key from Flytrap a release later.

**The built-in ruleset.** Each Flytrap release embeds a signed ruleset (`rules/baseline.tar.gz` and its `.sig` in the Flytrap repository), so installs work offline and start protected. Before a Flytrap release, copy `bundle-<version>.tar.gz` and `.sig` from the latest release here into Flytrap's `rules/` as `baseline.tar.gz` and `baseline.tar.gz.sig`.

## License

Apache-2.0. See [LICENSE](LICENSE). Built by [SafeNow.ai](https://safenow.ai).

<p align="center"><img src="docs/assets/logo.svg" width="56" alt=""></p>
