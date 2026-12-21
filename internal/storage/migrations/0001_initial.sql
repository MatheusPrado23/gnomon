CREATE TABLE cards (
    key        TEXT PRIMARY KEY,                 -- código normalizado, ex.: PROJ-123
    title      TEXT NOT NULL DEFAULT '',         -- reservado para a integração com o Jira
    created_at INTEGER NOT NULL                  -- unix s UTC
);

CREATE TABLE timers (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    card_key    TEXT    NOT NULL REFERENCES cards(key),
    status      TEXT    NOT NULL CHECK (status IN ('running', 'paused', 'finished')),
    started_at  INTEGER NOT NULL,
    finished_at INTEGER,
    CHECK ((status = 'finished') = (finished_at IS NOT NULL))
);
-- RN-02: no máximo um timer ativo
CREATE UNIQUE INDEX ux_timers_one_active ON timers ((status <> 'finished')) WHERE status <> 'finished';
CREATE INDEX ix_timers_card ON timers (card_key);

CREATE TABLE segments (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    timer_id         INTEGER NOT NULL REFERENCES timers(id) ON DELETE CASCADE,
    started_at       INTEGER NOT NULL,
    ended_at         INTEGER,
    duration_seconds INTEGER,
    end_reason       TEXT CHECK (end_reason IN ('pause', 'idle', 'finish', 'switch', 'recovery', 'shutdown')),
    CHECK ((ended_at IS NULL) = (duration_seconds IS NULL)),
    CHECK ((ended_at IS NULL) = (end_reason IS NULL)),
    CHECK (ended_at IS NULL OR ended_at >= started_at),
    CHECK (duration_seconds IS NULL OR duration_seconds = ended_at - started_at)
);
-- no máximo um segmento aberto por timer
CREATE UNIQUE INDEX ux_segments_one_open ON segments (timer_id) WHERE ended_at IS NULL;
CREATE INDEX ix_segments_period ON segments (started_at, ended_at);

CREATE TABLE app_state (
    key   TEXT PRIMARY KEY,                      -- ex.: heartbeat_at
    value TEXT NOT NULL
);
