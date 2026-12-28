-- A signed-in browser. The id is the SHA-256 hex of the cookie's random value, so a
-- leaked table cannot be replayed as a cookie (docs/architecture/erd/sign-up-and-sign-in-accounts-and-roles.md §3).
CREATE TABLE sessions (
    id         text PRIMARY KEY,
    member     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT fk_sessions_member FOREIGN KEY (member) REFERENCES members (id) ON DELETE CASCADE,
    CONSTRAINT ck_sessions_expiry_after_creation CHECK (expires_at > created_at),
    CONSTRAINT ck_sessions_id_sha256 CHECK (id ~ '^[0-9a-f]{64}$')
);

CREATE INDEX idx_sessions_member ON sessions (member);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);
