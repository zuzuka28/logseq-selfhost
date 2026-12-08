CREATE TABLE IF NOT EXISTS changes (
    revision INTEGER PRIMARY KEY AUTOINCREMENT,
    category TEXT NOT NULL,
    key TEXT NOT NULL,
    data BLOB,
    deleted INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS documents (
    category TEXT NOT NULL,
    key TEXT NOT NULL,
    data BLOB,
    deleted INTEGER NOT NULL,
    revision INTEGER NOT NULL,
    PRIMARY KEY (category, key)
);
CREATE TABLE IF NOT EXISTS operations (
    id TEXT PRIMARY KEY,
    fingerprint TEXT NOT NULL,
    result BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS migrations (name TEXT PRIMARY KEY);
