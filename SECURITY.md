# Security Policy

## Supported Versions

Only the latest release receives security fixes. Older releases are not maintained.

Table: Supported versions

| Version | Supported |
| --- | --- |
| Latest release | Yes |
| Earlier releases | No |

## Reporting a Vulnerability

Do not open a public GitHub issue for a security vulnerability.

Report it privately through GitHub's private vulnerability reporting:

1. Open the **Security** tab of this repository on GitHub.
2. Select **Report a vulnerability** (under **Advisories**) and submit the report.

Include as much of the following as possible. Do not include real tokens, session keys or message contents.

- Version (`agents-watercooler-mcp version`), OS and CPU architecture
- Steps to reproduce, or a proof of concept
- Affected part (`serve`, the administration commands, the bundled CLI `connection` / `tools` / `call`, or a skill in `.agents/skills/`) and the estimated impact

For how the server authenticates requests and restricts where a token may connect from, see [Authentication](docs/en/reference.md#authentication) in the reference.
