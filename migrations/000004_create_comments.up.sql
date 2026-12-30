CREATE TABLE comments (
    id         bigserial PRIMARY KEY,
    body       text NOT NULL,
    article_id bigint NOT NULL,
    author_id  bigint NOT NULL,
    created_at timestamptz,
    updated_at timestamptz,
    CONSTRAINT fk_comments_article FOREIGN KEY (article_id) REFERENCES articles (id) ON DELETE CASCADE,
    CONSTRAINT fk_comments_author FOREIGN KEY (author_id) REFERENCES users (id)
);

CREATE INDEX idx_comments_article_id ON comments (article_id);
CREATE INDEX idx_comments_author_id ON comments (author_id);
