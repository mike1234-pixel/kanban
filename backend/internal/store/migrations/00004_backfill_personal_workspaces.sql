-- Step 7, backfill: move existing data into the shape 00003 added.
-- Every user gets a personal workspace, as its owner, and every board moves
-- into its owner's workspace. After this, no board has a NULL workspace_id.

-- +goose Up

-- `pairs` picks a new workspace id for each user once, so both INSERTs below
-- use the same id for the same user.
WITH pairs AS (
  SELECT id AS user_id, name, gen_random_uuid() AS workspace_id
  FROM users
),
new_workspaces AS (
  INSERT INTO workspaces (id, name)
  SELECT workspace_id, name || '''s workspace' FROM pairs
)
INSERT INTO workspace_members (workspace_id, user_id, role)
SELECT workspace_id, user_id, 'owner' FROM pairs;

-- Each user has exactly one membership at this point: their personal workspace.
UPDATE boards b
SET workspace_id = m.workspace_id
FROM workspace_members m
WHERE m.user_id = b.owner_id;

-- +goose Down
UPDATE boards SET workspace_id = NULL;
DELETE FROM workspaces; -- ON DELETE CASCADE removes the memberships too
