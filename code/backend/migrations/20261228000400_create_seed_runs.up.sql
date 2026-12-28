-- Remembers that the demo seed ran, so a record the owner deleted is not resurrected on the next boot.
CREATE TABLE seed_runs (
    name   text PRIMARY KEY,
    ran_at timestamptz NOT NULL DEFAULT now()
);
