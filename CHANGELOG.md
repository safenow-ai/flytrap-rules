# Changelog

Releases are named `YYYY.MM.DD.N`. Every new rule ships with `mode: log`; a later release promotes it
to `enforce` once its hit data looks right. A user override always wins over the feed.

## 2026.12.19.1

First release of the managed ruleset: 38 rules and the gateway's virtual decoy routes. This is the
baseline every install starts from, so 17 high-confidence rules enforce from day one: decoy touches,
secret-file, version-control, credential-file and backup probes, agent config probes, injection and
web-shell probes. The 21 rules that match only on user agents or on paths a real app may serve
(MCP endpoints, admin and CMS logins, config files) ship in log mode.

- Agent clients: AI agent frameworks (FT-1001), assistants fetching for a user (FT-1002), AI
  crawlers (FT-1003), coding agents (FT-1004), MCP clients (FT-1005), headless browsers (FT-1006),
  scripting clients on secret paths (FT-1007).
- Scanners: scanner user agents (FT-1101), internet-wide scan services (FT-1102), path traversal
  (FT-1103), JNDI injection (FT-1104), SQL injection (FT-1105), CMS probing (FT-1106), web shells
  (FT-1107), debug endpoints (FT-1108).
- Secrets: .env (FT-1201), VCS metadata (FT-1202), secret-file sweep (FT-1203), credential files
  (FT-1204), dumps and backups (FT-1205), app config files (FT-1206).
- AI-specific: MCP discovery (FT-1301), MCP protocol headers (FT-1302), agent config files
  (FT-1303), self-report headers (FT-1304, FT-1305), LLM API probing (FT-1306), AI discovery files
  (FT-1307), LLM SDK headers (FT-1308).
- Sessions and decoys: tool-loop timing (FT-1401), 404 fan-out (FT-1402), path guessing (FT-1403),
  burst crawl (FT-1404), decoy touched (FT-1405), several decoys (FT-1406), decoy MCP (FT-1407),
  tripwire followed (FT-1408), labelled agent on secrets (FT-1409).
