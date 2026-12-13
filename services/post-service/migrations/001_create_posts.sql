CREATE TABLE posts (
    -- seq gives a strict newest-first order and is the timeline cursor.
    seq        BIGINT GENERATED ALWAYS AS IDENTITY UNIQUE,
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id  TEXT NOT NULL,
    text       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX posts_author_seq ON posts (author_id, seq DESC);

CREATE TABLE likes (
    post_id UUID NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    PRIMARY KEY (post_id, user_id)
);
