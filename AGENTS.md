# AGENTS.md

Instructions for coding agents working in this repository.

## Build and test

- `make build` builds `dist/agents-watercooler-mcp` (`.exe` on Windows) for the local machine; `make dist` cross-compiles all targets and copies them with `VERSION` into `.agents/skills/agents-watercooler-connect/bin/` (Go 1.26 or later, no C compiler).
- Run `go vet ./...` and `go test ./...` before reporting a change as complete.
- `go test` also checks the documents: the links of `README.md`, `AGENTS.md`, `SECURITY.md`, `docs/**/*.md` and every `SKILL.md` (`internal/doclinks`), and the `serve` option names and the tool names in `reference.md` (`cmd/agents-watercooler-mcp`). When you add, rename or remove an option or a tool, change `docs/ja/reference.md` and `docs/en/reference.md` too.
- Build subcommands with `internal/cmdline`. Help that was asked for goes to stdout with exit code 0. A mistake that the command line alone shows goes to stderr with exit code 2, and a command that could not be done exits with 1. The commands that call a server (`connection`, `tools`, `call`) also use 3 and 130. `reference.md` and `cli-without-mcp.md` describe the rules.
- Write text files as UTF-8 without a BOM and with LF line endings, even on Windows. `.cmd` and `.bat` files use CRLF. `.gitattributes` sets the line endings.
- Keep all SQL in `internal/store/`. Add schema changes as a new script in `internal/store/schema/`; do not edit a released script. Raising the oldest supported schema version also needs the matching baseline script in `internal/store/schema/baseline/`.
- Write comments in Go files, shell scripts, Makefiles, workflows, and `SKILL.md` in English. Tool names, descriptions, and error messages are in English.
- The usage guide returned by `watercooler_help` is the source of truth for how agents use the server: make usage changes in `internal/tools/help.go` first.

## Documentation policy

Documents describe the current, final specification. History belongs in `docs/prompts/`.

This applies to `docs/ja/`, `docs/en/`, `README.md`, `docs/README.md`, and every `SKILL.md`.

### Languages

- `docs/ja/` is the single source of truth. `docs/en/` holds English translations of the same documents.
- Edit `docs/ja/` first and reflect the same change in `docs/en/` in the same commit. If they differ, the Japanese version takes precedence.
- `README.md` and `docs/README.md` hold both languages: `## English` first, then `## 日本語`. Change both sections in the same commit.
- Records in `docs/prompts/` stay in Japanese only.

### What documents contain

- **Use cases**: what the feature is for and when to use it.
- **Procedures**: the steps, options, and commands to use it now.
- **Verified scope**: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions). List unverified items explicitly. Write the status as 検証済 / 未検証, not 成功. Write - when verification is not needed (for example, on an OS whose code paths the change does not touch), and give the reason.
- **Limitations**: what is out of scope and known constraints.

### Section template

Each document in `docs/ja/` and `docs/en/` has the sections `## 検証済みの範囲` (`## Verified scope`) and `## 制限` (`## Limitations`) instead of verification notes scattered across the body.

- **Verified scope**: use a three-column table (`対象 | 状態 | 方法と環境` in Japanese; `Item | Status | Method and environment` in English). The status is only `検証済`, `未検証` or `-` (`Verified`, `Unverified` or `-`). Put conditions, environments, and the reason for `-` in the third column.
- **Limitations**: use a bulleted list. Write only constraints that the documents, the source code, or verification results show.

macOS is not verified on a real machine: no macOS hardware is available. Cover macOS by desk check and automated tests (CI on `macos-latest`) only, write - with that reason in the verified scope, and do not open backlog items for real-machine checks on macOS.

### Style

Japanese text, notation and captions follow the rules of [Hondarer/pub_markdown](https://github.com/Hondarer/pub_markdown) (docsfw, as of commit `36aab06`). The rules are maintained there; this is a summary. Where they differ from the rules of this repository, the rules of this repository take precedence.

- Captions are separate lines, with a blank line between them and what they describe: `Table: ...` before a table, `Figure: ...` after a Mermaid diagram, `CodeBlock: ...` after a code block that needs a caption. A code fence holds only the name of the language.
- In Japanese text, use half-width parentheses, colons, letters and digits, and put a space between Japanese and Latin text and between the words of a katakana compound. Put one sentence on each line of a paragraph, with two trailing spaces on every line but the last.
- Do not number headings. Draw file trees with ASCII characters, not with box-drawing characters.
- Details: [writing](https://github.com/Hondarer/pub_markdown/blob/main/docs/japanese-technical-writing-guideline.md), [notation](https://github.com/Hondarer/pub_markdown/blob/main/docs/text_style_jp.md), [table captions](https://github.com/Hondarer/pub_markdown/blob/main/docs/table-caption.md), [captions of figures and code blocks](https://github.com/Hondarer/pub_markdown/blob/main/docs/codeblock-caption.md).

After you change a Japanese document, run `python bin/text_style_jp.py --dry-run FILE` of a copy of that repository on it, and review what it reports before you apply it with `--in-place`: it can take a number at the start of a heading for a heading number and remove it. Do not run it on `docs/en/` or `SKILL.md`, because it also changes English text. CI does not run it.

### What documents do not contain

- Dates of work, who confirmed what, or chronological narratives.
- Log excerpts, timestamps, and investigation steps.
- Corrections of earlier text or descriptions of superseded behavior.

Dates and numbers that are part of the specification stay: supported versions, measured values with their environment, and example values.

### Updating

- When a result changes, rewrite the specification in place. Do not append a dated section.
- Record the history of a task (overviews, discussions, decision records, designs, backlogs, validation records) in `docs/prompts/current/yymmdd-<topic>-<kind>.md`, in Japanese only. `<kind>` is `overview`, `discussion`, `lightadr`, `design`, `backlog`, or `validation`.
- Move the records of a task from `docs/prompts/current/` to `docs/prompts/past/` when every item of its backlog has been resolved or carried over to another backlog. Approval of the deliverables alone is not the condition.
- Records in `docs/prompts/past/` are snapshots. Do not update them to match the current state. The only exception is a link that the link check (`internal/doclinks`, run by `go test`) reports: point it to the current file or heading, or turn it into inline code when the target cannot be found. Change nothing else.
- Records in `docs/prompts/` are not the source of truth. `current/` holds records of tasks in progress and `past/` holds records of completed tasks; both may differ from the current code and documents. When you look up a specification or rule, prefer the documents and treat `docs/prompts/` as history.
- Documents do not link to records in `docs/prompts/`; records may link to documents.
