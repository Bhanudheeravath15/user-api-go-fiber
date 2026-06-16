-- Users table for the user-api service.
-- dob is stored as DATE (no time component, no timezone) which is the
-- semantically correct type for a date of birth.

CREATE TABLE IF NOT EXISTS users (
    id    SERIAL      PRIMARY KEY,
    name  TEXT        NOT NULL,
    dob   DATE        NOT NULL
);

-- Index on name for faster list/search queries.
CREATE INDEX IF NOT EXISTS idx_users_name ON users (name);
