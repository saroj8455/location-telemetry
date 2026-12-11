# CLAUDE.md

@AGENT.md
@memory.md

The two files above hold the full project guide and the live project state. This file only adds
Claude Code-specific notes.

## Start of every session
1. Read `memory.md` → "Current status" and "Next steps". Continue from there unless the user says otherwise.
2. Don't re-explore the whole repo; AGENT.md §4 maps every folder. Feature status: `docs/10-realtime-feature-plan.md`.

## While working
- Windows host, Git Bash + PowerShell available. No local Go → run Go via Docker
  (`golang:1.27` for `-race`, `golang:1.27-alpine` otherwise). In Git Bash prefix docker volume
  commands with `MSYS_NO_PATHCONV=1` and use `$(pwd -W)` for the host path. `make docker-test` in backend/.
- Angular builds work locally (`npx ng build`, Node 26 warning is OK). Docker image uses Node 20.
- Android: Gradle needs JDK 21. Set `JAVA_HOME="C:\Program Files\Eclipse Adoptium\jdk-21.0.13.9-hotspot"`
  for the command, or use `npm run android:run`. Device: Pixel 6a over USB (`adb devices`).
- Never print or `cat` the root `.env` (contains Atlas credentials + JWT secret). Check keys with `grep -c`.
- Verify with `docker compose up -d --build`, then smoke-test `/api/summary`. A Node e2e WS script pattern is in the
  task log (two users, JOIN_ROOM/WATCH_LOCATIONS, chat + ping).
- Keep docs in `docs/` in sync with code (learning + interview material: explain *why*, not just *what*).

## Git
**Do not commit or push** until the user has reviewed the changes and said so (see AGENT.md §5b).

## End of every session / before context runs out
Update `memory.md`: task log entry (date, what changed), current status, next steps.
