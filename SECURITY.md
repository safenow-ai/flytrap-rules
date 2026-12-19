# Security policy

Please report vulnerabilities privately through [GitHub's private vulnerability reporting](https://github.com/safenow-ai/flytrap-rules/security/advisories/new), or by email to security@safenow.ai. Don't open a public issue. We aim to reply within three working days and will credit you in the release notes unless you'd rather we didn't.

**In scope:**

- Anything that makes Flytrap install or load a ruleset that wasn't signed by this repository's release workflow: signature or checksum bypasses, downgrade or replay of an old ruleset, tampering with `latest.json`.
- A rule expression that crashes Flytrap, escapes its cost limits or slows the gateway down noticeably.
- A systematic way past the managed rules as a whole (one rule missing one request is a normal issue).

If you believe the signing key is compromised, email security@safenow.ai straight away.

**Supported versions:** the latest ruleset and the latest Flytrap release.
