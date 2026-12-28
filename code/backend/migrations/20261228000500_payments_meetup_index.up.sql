-- Every billing read starts from "all payments of this meetup"; both unique keys on payments are
-- partial and cannot serve that predicate (docs/architecture/erd/split-the-bill-*.md section 1).
CREATE INDEX IF NOT EXISTS idx_payments_meetup ON payments (meetup, position, id);
