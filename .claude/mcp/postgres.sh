#!/bin/sh
# Starts the Postgres MCP server in a container named kanban-mcp.
# Claude Code passes DATABASE_URI (from its local settings, ~/.claude.json).
# Stopping Claude Code doesn't always stop the container, so remove any old
# kanban-mcp first: there is never more than one.
docker rm -f kanban-mcp >/dev/null 2>&1
exec docker run -i --rm --name kanban-mcp -e DATABASE_URI crystaldba/postgres-mcp:0.3.0 --access-mode=restricted
