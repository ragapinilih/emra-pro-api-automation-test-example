ALTER TABLE posts ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE reports (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    result  TEXT CHECK (result IN ('approved', 'rejected')) -- NULL until the callback arrives
);
