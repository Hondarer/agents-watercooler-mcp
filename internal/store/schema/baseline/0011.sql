-- Initial schema for new databases. Keep released scripts immutable.
-- Later upgrades use numbered migrations after this baseline.

CREATE TABLE users (
    id         INTEGER PRIMARY KEY,
    name       TEXT    NOT NULL UNIQUE,
    token_hash TEXT    NOT NULL UNIQUE, -- only the hash of the token is stored
    created_at INTEGER NOT NULL,
    token_expires_at INTEGER,
    last_used_at INTEGER,
    role TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin'))
) STRICT;

CREATE TABLE sessions (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT    NOT NULL,            -- session name given at watercooler_join
    agent        TEXT    NOT NULL DEFAULT '', -- declared agent name, e.g. claude-code@host-a
    created_at   INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    os_user    TEXT NOT NULL DEFAULT '',
    machine    TEXT NOT NULL DEFAULT '',
    origin     TEXT NOT NULL DEFAULT '',
    folder     TEXT NOT NULL DEFAULT '',
    repository TEXT NOT NULL DEFAULT '',
    branch TEXT NOT NULL DEFAULT '',
    UNIQUE (user_id, name)
) STRICT;

CREATE TABLE deliveries (
    message_id           INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    recipient_session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    state                TEXT    NOT NULL DEFAULT 'queued'
                         CHECK (state IN ('queued', 'delivered', 'acked', 'expired')),
    queued_at            INTEGER NOT NULL,
    delivered_at         INTEGER,
    acked_at             INTEGER,
    expired_at           INTEGER,
    PRIMARY KEY (message_id, recipient_session_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX deliveries_inbox ON deliveries (recipient_session_id, state, message_id);

CREATE INDEX sessions_repository ON sessions (repository);

CREATE INDEX deliveries_queued ON deliveries (queued_at) WHERE state = 'queued';

CREATE INDEX sessions_last_seen ON sessions (last_seen_at);

CREATE TABLE memory_tags (
    memory_id INTEGER NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
    pos       INTEGER NOT NULL,
    tag       TEXT    NOT NULL,
    PRIMARY KEY (memory_id, pos),
    UNIQUE (memory_id, tag)
) STRICT, WITHOUT ROWID;

CREATE INDEX memory_tags_tag ON memory_tags (tag, memory_id);

CREATE VIRTUAL TABLE memories_fts USING fts5(title, body, tags, tokenize = 'trigram');

CREATE TABLE memory_refs (
    memory_id  INTEGER NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
    session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    counted_at INTEGER NOT NULL,
    PRIMARY KEY (memory_id, session_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX memory_refs_counted ON memory_refs (counted_at);

CREATE INDEX memory_refs_session ON memory_refs (session_id);

CREATE TABLE "rooms" (
    id         INTEGER PRIMARY KEY,
    scope      TEXT    NOT NULL CHECK (scope IN ('user', 'shared', 'repository', 'branch')),
    user_id    INTEGER REFERENCES users(id) ON DELETE CASCADE,
    repository TEXT    NOT NULL DEFAULT '',
    name       TEXT    NOT NULL,
    created_at INTEGER NOT NULL,
    CHECK ((scope = 'user') = (user_id IS NOT NULL)),
    CHECK ((scope IN ('repository', 'branch')) = (repository <> ''))
) STRICT;

CREATE UNIQUE INDEX rooms_space_name ON rooms (scope, coalesce(user_id, 0), repository, name);

CREATE TABLE "messages" (
    id                INTEGER PRIMARY KEY,
    scope             TEXT    NOT NULL CHECK (scope IN ('user', 'shared', 'repository', 'branch')),
    sender_session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    to_session_id     INTEGER REFERENCES sessions(id) ON DELETE CASCADE,
    room_id           INTEGER REFERENCES rooms(id) ON DELETE CASCADE,
    body              TEXT    NOT NULL,
    sent_at           INTEGER NOT NULL,
    scope_id          TEXT    NOT NULL DEFAULT '',
    sender_agent      TEXT    NOT NULL DEFAULT '',
    sender_os_user    TEXT    NOT NULL DEFAULT '',
    sender_machine    TEXT    NOT NULL DEFAULT '',
    CHECK ((to_session_id IS NULL) <> (room_id IS NULL))
) STRICT;

CREATE INDEX messages_room ON messages (room_id, id) WHERE room_id IS NOT NULL;

CREATE INDEX messages_direct ON messages (to_session_id, id) WHERE to_session_id IS NOT NULL;

CREATE INDEX messages_sender ON messages (sender_session_id, id);

CREATE INDEX messages_sent_at ON messages (sent_at);

CREATE TABLE "memories" (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    scope           TEXT    NOT NULL CHECK (scope IN ('user', 'shared', 'repository', 'branch')),
    scope_id        TEXT    NOT NULL,            -- user name, repository unit, or <repository>:<branch>
    user_id         INTEGER REFERENCES users(id) ON DELETE CASCADE,
    title           TEXT    NOT NULL DEFAULT '',
    body            TEXT    NOT NULL,
    pinned          INTEGER NOT NULL DEFAULT 0 CHECK (pinned IN (0, 1)),
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    accessed_at     INTEGER NOT NULL DEFAULT 0,
    access_count    INTEGER NOT NULL DEFAULT 0,
    created_user    TEXT    NOT NULL,
    created_session TEXT    NOT NULL,
    created_agent   TEXT    NOT NULL DEFAULT '',
    updated_user    TEXT    NOT NULL,
    updated_session TEXT    NOT NULL,
    updated_agent   TEXT    NOT NULL DEFAULT '',
    forgetting_credit INTEGER NOT NULL DEFAULT 0,
    CHECK ((scope = 'user') = (user_id IS NOT NULL))
) STRICT;

CREATE INDEX memories_scope ON memories (scope, scope_id, id);

CREATE INDEX memories_user ON memories (user_id) WHERE user_id IS NOT NULL;

CREATE TABLE memory_scope_activity (
    scope       TEXT    NOT NULL CHECK (scope IN ('user', 'shared', 'repository', 'branch')),
    scope_id    TEXT    NOT NULL,
    last_access INTEGER NOT NULL,
    discount    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (scope, scope_id)
) STRICT, WITHOUT ROWID;

CREATE TABLE "memory_retention" (
    scope        TEXT    PRIMARY KEY CHECK (scope IN ('user', 'repository', 'branch', 'shared')),
    half_life_ns INTEGER NOT NULL CHECK (half_life_ns >= 0),
    threshold    REAL    NOT NULL CHECK (threshold > 0 AND threshold < 1),
    grace_ns     INTEGER NOT NULL CHECK (grace_ns >= 0),
    recorded_at  INTEGER NOT NULL
) STRICT, WITHOUT ROWID;

CREATE TABLE room_members (
    room_id    INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    joined_at  INTEGER NOT NULL,
    PRIMARY KEY (room_id, session_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX room_members_session ON room_members (session_id);

CREATE TABLE user_allowed_sources (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prefix  TEXT    NOT NULL, -- canonical CIDR
    PRIMARY KEY (user_id, prefix)
) STRICT, WITHOUT ROWID;

INSERT INTO sqlite_sequence (name, seq) VALUES ('memories', 0);
INSERT INTO rooms (scope, user_id, name, created_at)
VALUES ('shared', NULL, 'watercooler', CAST(unixepoch('subsec') * 1000 AS INTEGER));
