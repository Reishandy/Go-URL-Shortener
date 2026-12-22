CREATE TABLE links (
    id              INTEGER PRIMARY KEY,
    slug            TEXT    NOT NULL UNIQUE,
    target_url      TEXT    NOT NULL,
    title           TEXT    NOT NULL DEFAULT '',
    click_count     INTEGER NOT NULL DEFAULT 0,
    last_clicked_at TEXT,
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TEXT    NOT NULL,
    updated_at      TEXT    NOT NULL
);
