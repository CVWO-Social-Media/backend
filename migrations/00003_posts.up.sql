CREATE TABLE posts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    topic_id BIGINT NOT NULL
        REFERENCES topics(id) ON DELETE RESTRICT,
    author_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(150) NOT NULL,
    content TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_by BIGINT
        REFERENCES users(id) ON DELETE RESTRICT,
    reviewed_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    rejection_reason VARCHAR(500),

    CONSTRAINT post_title_format
        CHECK (title = BTRIM(title) AND title ~ '[^[:space:]]'),
    
    CONSTRAINT posts_content_format
        CHECK (
            CHAR_LENGTH(content) BETWEEN 1 AND 10000
            AND content ~ '[^[:space:]]'
        ),

    CONSTRAINT posts_status_valid
        CHECK (status IN ('pending', 'approved', 'rejected')),

    CONSTRAINT posts_no_self_review
        CHECK (reviewed_by IS NULL OR reviewed_by <> author_id),

    CONSTRAINT posts_review_state
        CHECK (
            (
                status = 'pending'
                AND reviewed_by IS NULL
                AND reviewed_at IS NULL
                AND published_at IS NULL
                AND rejection_reason IS NULL
            )
            OR (
                status = 'approved'
                AND reviewed_by IS NOT NULL
                AND reviewed_at IS NOT NULL
                AND published_at IS NOT NULL
                AND rejection_reason IS NULL
            )
            OR (
                status = 'rejected'
                AND reviewed_by IS NOT NULL
                AND reviewed_at IS NOT NULL
                AND published_at IS NULL
                AND rejection_reason IS NOT NULL
                AND rejection_reason ~ '[^[:space]]'
            )
        )
);

CREATE INDEX posts_topic_feed_idx
    ON posts (topic_id, published_at DESC, id DESC)
    WHERE status = 'approved';

CREATE INDEX posts_topic_pending_idx
    ON posts (topic_id, created_at, id)
    WHERE status = 'pending';

CREATE INDEX posts_pending_idx
    ON posts (created_at, id)
    WHERE status = 'pending';

CREATE INDEX posts_author_idx
    ON posts (author_id, created_at DESC, id DESC);