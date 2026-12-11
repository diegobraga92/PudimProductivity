-- 005_workout_routines.sql: reusable workout routines and their ordered exercises.

CREATE TABLE IF NOT EXISTS workout_routines (
    id         UUID PRIMARY KEY,
    name       TEXT NOT NULL CHECK (btrim(name) <> ''),
    notes      TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS workout_exercises (
    id               UUID PRIMARY KEY,
    routine_id       UUID NOT NULL REFERENCES workout_routines(id) ON DELETE CASCADE,
    name             TEXT NOT NULL CHECK (btrim(name) <> ''),
    position         INTEGER NOT NULL DEFAULT 0 CHECK (position >= 0),
    sets             INTEGER NOT NULL DEFAULT 1 CHECK (sets BETWEEN 1 AND 100),
    reps             INTEGER CHECK (reps BETWEEN 1 AND 10000),
    weight_kg        NUMERIC(8, 2) CHECK (weight_kg >= 0),
    duration_seconds INTEGER CHECK (duration_seconds BETWEEN 1 AND 86400),
    rest_seconds     INTEGER NOT NULL DEFAULT 60 CHECK (rest_seconds BETWEEN 0 AND 3600),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (reps IS NOT NULL OR duration_seconds IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_workout_exercises_routine
    ON workout_exercises (routine_id, position);
