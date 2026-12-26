CREATE TABLE post_images (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    post_id BIGINT NOT NULL
        REFERENCES posts(id) ON DELETE CASCADE,
    position SMALLINT NOT NULL,
    media_type TEXT NOT NULL,
    image_data BYTEA NOT NULL,
    alt_text VARCHAR(250),

    CONSTRAINT post_images_position_range
        CHECK (position BETWEEN 1 AND 5),
    
    CONSTRAINT post_images_position_unique
        UNIQUE (post_id, position),

    CONSTRAINT post_images_media_type
        CHECK (media_type IN ('image/jpeq', 'image/png')),

    CONSTRAINT post_images_size
        CHECK (OCTET_LENGTH(image_data) BETWEEN 1 and 524880)
);