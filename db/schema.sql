CREATE TABLE IF NOT EXISTS articles (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    pub_date TIMESTAMP NOT NULL,
    link TEXT NOT NULL UNIQUE,
    source TEXT NOT NULL
);