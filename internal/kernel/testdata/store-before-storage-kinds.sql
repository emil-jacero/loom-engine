-- A store from before storage kinds: the output of sqlite3 .dump on a store
-- that the code of commit 0a8f95f wrote, the last one before the change
-- outside-kinds. The table facts holds facts of a person and of a step, and
-- no row for a storage kind. The tests of such a store build their database
-- from this text, never from the code.
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE runs (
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
INSERT INTO runs VALUES('r-1','diary','./workflows/diary','diary-1','{"schema":"loom.workflow/v1","name":"diary","entry":"write","steps":[{"id":"write","kind":"agent","module":"./modules/write","on":{"done":"deliver"}}],"memory":{"diary":{"description":"The notes.","write":true}}}','{"question":"Why is the sky blue?"}','deliver','delivered','{"write":1}',0,'2026-12-13T11:00:00Z','2026-12-13T11:45:00.25Z');
CREATE TABLE journal (
	seq    INTEGER PRIMARY KEY,
	run_id TEXT NOT NULL,
	time   TEXT NOT NULL,
	event  TEXT NOT NULL,
	step   TEXT NOT NULL,
	attrs  TEXT NOT NULL,
	body   TEXT NOT NULL
);
INSERT INTO journal VALUES(1,'r-1','2026-12-13T11:00:00Z','loom.run.start','write','{"module":"./workflows/diary","module_digest":"diary-1","workflow":"diary"}','{"input":{"question":"Why is the sky blue?"},"memory":{"diary":{"artifact":"notes","revision":2,"digest":"662ce164971c41e7a7c751980eb5360af5ac76817b9c70924992e0f3593be18d"}},"topology":{"schema":"loom.workflow/v1","name":"diary","entry":"write","steps":[{"id":"write","kind":"agent","module":"./modules/write","on":{"done":"deliver"}}],"memory":{"diary":{"description":"The notes.","write":true}}}}');
INSERT INTO journal VALUES(2,'r-1','2026-12-13T11:00:00Z','loom.step.start','write','{"launch":1}','{}');
INSERT INTO journal VALUES(3,'r-1','2026-12-13T11:45:00.25Z','loom.step.end','write','{"outcome":"done","tool_calls":null}','{"artifacts":[{"name":"report.md","media_type":"text/markdown","digest":"6c04e75051ff905dcd2abc832cddafd36c591f28c1ad132223cd158177f28cfc","revision":1,"why":"The report of the run.","facts":{"confidence":"high"}},{"name":"notes.md","media_type":"text/markdown","digest":"f40b3da10acbe28d24eef63dca934fdf99e543b951fc77934158f5a3b8b7f133","revision":3,"why":"Say why.","memory":"diary","facts":{"language":"en"}}],"conversations":null,"output":{"title":"Report"}}');
INSERT INTO journal VALUES(4,'r-1','2026-12-13T11:45:00.25Z','loom.run.end','deliver','{"status":"delivered"}','{}');
CREATE TABLE feedback (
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
CREATE TABLE revisions (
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
INSERT INTO revisions VALUES(1,'notes',1,'f8a04b6a23cbf3d73a67f76b64ca3b2e69b4eef0fe9b129777ca94f34cae09c1','text/markdown','person','','','The first notes.','2026-12-10T08:00:00.5Z');
INSERT INTO revisions VALUES(2,'notes',2,'662ce164971c41e7a7c751980eb5360af5ac76817b9c70924992e0f3593be18d','text/markdown','person','','','Say when.','2026-12-11T09:15:00Z');
INSERT INTO revisions VALUES(3,'rules',1,'239759f7520a4838fa437baa97c11da1bbef566860b7373d86b950b17849fb0a','text/plain','person','','','The rules of the team.','2026-12-12T10:30:00Z');
INSERT INTO revisions VALUES(4,'r-1/report.md',1,'6c04e75051ff905dcd2abc832cddafd36c591f28c1ad132223cd158177f28cfc','text/markdown','run','r-1','write','The report of the run.','2026-12-13T11:45:00.25Z');
INSERT INTO revisions VALUES(5,'notes',3,'f40b3da10acbe28d24eef63dca934fdf99e543b951fc77934158f5a3b8b7f133','text/markdown','run','r-1','write','Say why.','2026-12-13T11:45:00.25Z');
CREATE TABLE facts (
	artifact TEXT NOT NULL,
	number   INTEGER NOT NULL,
	name     TEXT NOT NULL,
	value    TEXT NOT NULL,
	PRIMARY KEY (artifact, number, name)
);
INSERT INTO facts VALUES('notes',1,'source','feed');
INSERT INTO facts VALUES('notes',1,'year','2026');
INSERT INTO facts VALUES('rules',1,'place','Oslo');
INSERT INTO facts VALUES('rules',1,'source','git+https://example.invalid/rules.git@main');
INSERT INTO facts VALUES('rules',1,'storage_kind','git');
INSERT INTO facts VALUES('r-1/report.md',1,'confidence','high');
INSERT INTO facts VALUES('notes',3,'language','en');
CREATE TABLE bodies (
	digest TEXT PRIMARY KEY,
	size   INTEGER NOT NULL,
	data   BLOB NOT NULL
);
CREATE INDEX journal_run ON journal (run_id, seq);
CREATE INDEX feedback_run ON feedback (run, seq);
COMMIT;
