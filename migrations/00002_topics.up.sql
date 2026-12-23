CREATE TABLE topics (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(80) NOT NULL,
    description VARCHAR(240) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT topics_name_format
        CHECK (name = BTRIM(name) AND name <> '')
);

CREATE UNIQUE INDEX topics_name_lower_idx
    ON topics (LOWER(name));

CREATE TABLE topic_admins (
    topic_id BIGINT NOT NULL
        REFERENCES topics(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    PRIMARY KEY (topic_id, user_id)
);

CREATE INDEX topic_admins_user_idx
    ON topic_admins (user_id);