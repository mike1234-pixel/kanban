-- Step 7, contract: every board now has a workspace (00004), and no code
-- reads or writes owner_id any more, so remove the old shape.

-- +goose Up
ALTER TABLE boards ALTER COLUMN workspace_id SET NOT NULL;
CREATE INDEX boards_workspace_id_idx ON boards (workspace_id);
ALTER TABLE boards DROP COLUMN owner_id; -- also drops boards_owner_id_idx

-- +goose Down
-- Put owner_id back, filled from each workspace's owner.
ALTER TABLE boards ADD COLUMN owner_id UUID REFERENCES users(id) ON DELETE CASCADE;
UPDATE boards b SET owner_id = m.user_id
FROM workspace_members m
WHERE m.workspace_id = b.workspace_id AND m.role = 'owner';
CREATE INDEX boards_owner_id_idx ON boards (owner_id);
DROP INDEX boards_workspace_id_idx;
ALTER TABLE boards ALTER COLUMN workspace_id DROP NOT NULL;
