# CLAUDE.md

@AGENT.md
@memory.md

The two files above hold the full project guide and the live project state. This file only adds
Claude Code-specific notes.

## Start of every session
1. Read `memory.md` → "Current status" and "Next steps". Continue from there unless the user says otherwise.
2. Don't re-explore the whole repo; AGENT.md §4 maps every folder.

## While working
- Windows host, Git Bash + PowerShell available. No local Go and Node is v26 → run Go/Angular
  tooling through Docker images (`golang:1.22-alpine`, `node:20-alpine`). In Git Bash prefix
  docker volume commands with `MSYS_NO_PATHCONV=1` and use `$(pwd -W)` for the host path.
- Verify with `docker compose build`, plus `go test ./...` in the golang image.
- Keep docs in `docs/` in sync with code (it's learning + interview material: explain *why*, not just *what*).

## End of every session / before context runs out
Update `memory.md`: task log entry (date, what changed), current status, next steps.
