-- +goose Up
CREATE TYPE fio_phase    AS ENUM ('backlog', 'todo', 'in_progress', 'review', 'done', 'canceled');
CREATE TYPE fio_priority AS ENUM ('urgent', 'high', 'medium', 'low', 'none');
CREATE TYPE fio_status   AS ENUM ('open', 'closed');

CREATE TABLE fio (
  id        uuid PRIMARY KEY,
  number    bigint NOT NULL UNIQUE CHECK (number >= 1),
  title     text NOT NULL,
  body      text NOT NULL,
  priority  fio_priority NOT NULL,
  phase     fio_phase NOT NULL,
  status    fio_status NOT NULL GENERATED ALWAYS AS (
              CASE WHEN phase IN ('done', 'canceled') THEN 'closed'::fio_status
                   ELSE 'open'::fio_status END) STORED,
  author_id uuid NOT NULL
);

-- One sequence shared by every Fio: a single-row counter, taken inside the
-- transaction that inserts the Fio so a rollback returns the Number.
CREATE TABLE fio_number (
  singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
  last      bigint  NOT NULL
);

-- +goose Down
DROP TABLE fio_number;
DROP TABLE fio;
DROP TYPE fio_status;
DROP TYPE fio_priority;
DROP TYPE fio_phase;
