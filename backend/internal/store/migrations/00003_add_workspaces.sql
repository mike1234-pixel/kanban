-- Step 7, expand: add the new shape next to the old one. Nothing reads it yet,
-- so the app keeps working. boards.workspace_id is nullable for now because
-- existing boards have no workspace until the backfill (00004).

-- +goose Up
CREATE TABLE workspaces (
  id UUID PRIMARY KEY,
  name VARCHAR(150) NOT NULL, -- room for "<user name>'s workspace"
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE workspace_members (
  workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK (role IN ('owner', 'editor', 'viewer')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (workspace_id, user_id)
);

-- The primary key's index starts with workspace_id, so "Ada's workspaces"
-- needs its own index.
CREATE INDEX workspace_members_user_id_idx ON workspace_members (user_id);

ALTER TABLE boards ADD COLUMN workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE boards DROP COLUMN workspace_id;
DROP TABLE workspace_members;
DROP TABLE workspaces;
