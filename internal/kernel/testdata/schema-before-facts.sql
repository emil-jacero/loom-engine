-- The schema of the store before the table facts, as main held it in
-- internal/kernel/sqlite.go before the change artifact-model. The tests of
-- an old store build their database from this text, never from the code.
CREATE TABLE IF NOT EXISTS runs (
	id            TEXT PRIMARY KEY,
	workflow      TEXT NOT NULL,
	module        TEXT NOT NULL,
	module_digest TEXT NOT NULL,
	topology      TEXT NOT NULL,
	input         TEXT NOT NULL,
	state         TEXT NOT NULL,
	status        TEXT NOT NULL,
	visits        TEXT NOT NULL,
	launches      INTEGER NOT NULL,
	created       TEXT NOT NULL,
	updated       TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS journal (
	seq    INTEGER PRIMARY KEY,
	run_id TEXT NOT NULL,
	time   TEXT NOT NULL,
	event  TEXT NOT NULL,
	step   TEXT NOT NULL,
	attrs  TEXT NOT NULL,
	body   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS journal_run ON journal (run_id, seq);
CREATE TABLE IF NOT EXISTS feedback (
	seq             INTEGER PRIMARY KEY,
	id              TEXT NOT NULL UNIQUE,
	time            TEXT NOT NULL,
	run             TEXT NOT NULL,
	step            TEXT NOT NULL,
	artifact_digest TEXT NOT NULL,
	selector        TEXT NOT NULL,
	kind            TEXT NOT NULL,
	scope           TEXT NOT NULL,
	value           TEXT NOT NULL,
	reason          TEXT NOT NULL,
	repeats         TEXT NOT NULL,
	author          TEXT NOT NULL,
	failed          TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS feedback_run ON feedback (run, seq);
CREATE TABLE IF NOT EXISTS revisions (
	seq        INTEGER PRIMARY KEY,
	artifact   TEXT NOT NULL,
	number     INTEGER NOT NULL,
	digest     TEXT NOT NULL,
	media_type TEXT NOT NULL,
	maker      TEXT NOT NULL,
	run        TEXT NOT NULL,
	step       TEXT NOT NULL,
	why        TEXT NOT NULL,
	time       TEXT NOT NULL,
	UNIQUE (artifact, number)
);
CREATE TABLE IF NOT EXISTS bodies (
	digest TEXT PRIMARY KEY,
	size   INTEGER NOT NULL,
	data   BLOB NOT NULL
);
