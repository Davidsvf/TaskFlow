CREATE TABLE IF NOT EXISTS project_members (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE RESTRICT,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    role       VARCHAR(20) NOT NULL DEFAULT 'member'
               CHECK (role IN ('manager', 'member')),
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_project_members_user_id ON project_members(user_id);