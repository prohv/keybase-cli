package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergePreservesCommentsAndLocalVars(t *testing.T) {
	existing := "# Local development config\nLOCAL_ONLY=keep-me\nAPI_KEY=old_value\nexport PORT=3000\n\n# End\n"
	updates := []Entry{
		{Name: "API_KEY", Value: "new_secret"},
		{Name: "PORT", Value: "8080"},
		{Name: "DB_URL", Value: "postgres://user:p@ss#1@localhost/db"},
		{Name: "MULTILINE", Value: "line1\nline2"},
	}

	got, stats := Merge(existing, updates)
	want := "# Local development config\n" +
		"LOCAL_ONLY=keep-me\n" +
		"API_KEY=new_secret\n" +
		"export PORT=8080\n" +
		"\n" +
		"# End\n" +
		"DB_URL=\"postgres://user:p@ss#1@localhost/db\"\n" +
		"MULTILINE=\"line1\\nline2\"\n"

	if got != want {
		t.Fatalf("merged content mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
	if stats.Updated != 2 || stats.Added != 2 || stats.Preserved != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestMergeFileAtomicWrite(t *testing.T) {
	target := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(target, []byte("LOCAL=1\nOLD=before\n"), 0600); err != nil {
		t.Fatalf("seed .env failed: %v", err)
	}

	stats, err := MergeFile(target, []Entry{
		{Name: "OLD", Value: "after"},
		{Name: "NEW_KEY", Value: "hello world"},
	})
	if err != nil {
		t.Fatalf("MergeFile failed: %v", err)
	}
	if stats.Updated != 1 || stats.Added != 1 || stats.Preserved != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	want := "LOCAL=1\nOLD=after\nNEW_KEY=\"hello world\"\n"
	if string(raw) != want {
		t.Fatalf("file mismatch:\ngot:\n%s\nwant:\n%s", string(raw), want)
	}
}
