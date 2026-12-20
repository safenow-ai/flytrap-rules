# Contributing

The most useful contributions to the managed rules:

- **False positives.** A rule that matched a real user, a real client or a legitimate agent. Open a [false positive report](https://github.com/safenow-ai/flytrap-rules/issues/new?template=false_positive.yml) with the request (path, method, user agent, relevant headers; redact anything private) and what it was. Meanwhile, turn the rule off or back to `log` with an override (see the README).
- **New rules.** A behaviour that tells an attacker apart from everyone else. Open a [rule proposal](https://github.com/safenow-ai/flytrap-rules/issues/new?template=new_rule.yml) or a pull request with the rule file.
- **Ways past a rule.** An attacker request a rule should catch but doesn't. Open an issue with the request; if it's a way past Flytrap as a whole, use [SECURITY.md](SECURITY.md) instead.

## A pull request with a rule

1. Add `rules/FT-<4 digits>.yaml` (take the next free number in its group: 10xx clients, 11xx scanners and attack probes, 12xx secrets and recon, 13xx AI agents and MCP, 14xx session behaviour and decoys). A new rule ships with `mode: log` and never with `action: block`.
2. Give it tests: at least one request it must match and one benign request it must not. The benign one matters more.
3. Changing an existing rule: bump its `version`, and add a test for the case that prompted the change.
4. Add it to the table in the README.
5. Add a line to the next `## YYYY.MM.DD.N` section of `CHANGELOG.md` (the release fills in the version).
6. Run the checks:

   ```sh
   flytrap rules test rules/
   go run ./scripts/build-bundle build --out dist --initial
   gofmt -l . && go vet ./...
   ```

The rules for rules (cost, modes, never acting on the client) are in the [README](README.md#writing-and-changing-rules).

## How pull requests land

This repository is developed inside SafeNow.ai's monorepo and published here with its full history. Open pull requests here as usual. A maintainer imports your commits into the monorepo with your authorship intact; once they reach `main`, they are published here, a signed ruleset release follows, and your pull request is closed with a link to it.

Please follow the [code of conduct](CODE_OF_CONDUCT.md).
