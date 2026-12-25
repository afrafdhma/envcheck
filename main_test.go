package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareEnvHidesSecrets(t *testing.T) {
	dir := t.TempDir()
	ex := filepath.Join(dir, ".env.example")
	env := filepath.Join(dir, ".env")

	_ = os.WriteFile(ex, []byte("# comment\nAPP_NAME=\nAPI_KEY=\nDB_URL=\n"), 0600)
	_ = os.WriteFile(env, []byte("APP_NAME=demo\nAPI_KEY=SUPER_SECRET_VALUE\nDB_URL=\nEXTRA_VAR=1\n"), 0600)

	rep, err := CompareEnv(ex, env)
	if err != nil {
		t.Fatalf("CompareEnv error: %v", err)
	}
	if rep.OK {
		t.Fatal("expected report to be invalid because DB_URL is empty")
	}
	if len(rep.Empty) != 1 || rep.Empty[0] != "DB_URL" {
		t.Fatalf("unexpected empty keys: %v", rep.Empty)
	}
	if len(rep.Extra) != 1 || rep.Extra[0] != "EXTRA_VAR" {
		t.Fatalf("unexpected extra keys: %v", rep.Extra)
	}
	out := FormatReport(rep)
	if strings.Contains(out, "SUPER_SECRET_VALUE") {
		t.Fatal("secret value leaked into report!")
	}
}
