package kernel

import (
	"path/filepath"
	"testing"
)

func TestARecordFromBeforeTargetsIsFoundByItsRunStepAndDigest(t *testing.T) {
	s, err := OpenSQLite(filepath.Join(t.TempDir(), "loom.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	for n := 1; n <= 2; n++ {
		exec(`INSERT INTO revisions (artifact, number, digest, media_type, maker, run, step, why, time) VALUES ('r-1/plan.md', ?, 'd', 'text/markdown', 'run', 'r-1', 'scope', 'w', 't')`, n)
	}
	exec(`INSERT INTO feedback (id, time, run, step, artifact_digest, selector, kind, scope, value, reason, repeats, author)
		VALUES ('f-1', 't', 'r-1', 'scope', 'd', 'null', 'comment', '', '"old"', '', '', '{"kind":"person"}'),
		       ('f-2', 't', 'r-2', 'scope', 'd', 'null', 'comment', '', '"of another run"', '', '', '{"kind":"person"}')`)
	got, err := s.FeedbackOn("r-1/plan.md")
	if err != nil || len(got) != 1 || got[0].ID != "f-1" || got[0].Revision != 2 {
		t.Fatalf("the records are %+v, %v; want f-1 on revision 2", got, err)
	}
	by, err := s.AuthorOf(Revision{Artifact: "r-1/plan.md", Number: 1, Maker: MakerRun, Run: "r-1", Step: "scope"})
	if err != nil || by.Kind != ActorLaunch || by.Name != "run/r-1/step/scope" || by.For == nil || *by.For != LocalPerson {
		t.Fatalf("the author of an old revision is %+v, %v", by, err)
	}
}
