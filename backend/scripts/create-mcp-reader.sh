#!/bin/sh
# Creates mcp_reader: a read-only database user for the Postgres MCP server.
# Run once, from backend/: ./scripts/create-mcp-reader.sh
# The password comes from MCP_DB_PASSWORD in .env, so it never goes in git.
set -e
set -a; . ./.env; set +a
: "${MCP_DB_PASSWORD:?add MCP_DB_PASSWORD to .env first}"

# -v pw=… sets a psql variable; :'pw' below inserts it as a quoted SQL string.
docker exec -i kanban_postgres psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -v pw="$MCP_DB_PASSWORD" <<'SQL'
CREATE ROLE mcp_reader LOGIN PASSWORD :'pw';
GRANT CONNECT ON DATABASE kanban TO mcp_reader;
GRANT USAGE ON SCHEMA public TO mcp_reader;
-- Only what's needed: no sessions, and no users.password_hash.
GRANT SELECT ON boards, columns, cards, card_movements, workspaces, workspace_members TO mcp_reader;
GRANT SELECT (id, name, email, created_at) ON users TO mcp_reader;
SQL
