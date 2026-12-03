package cli_test

import (
	"ator/internal/cli"
	"ator/internal/engine"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineCLIWorkflow(t *testing.T) {
	home := t.TempDir()
	agent := filepath.Join(t.TempDir(), "reader")
	docs := t.TempDir()
	if err := os.WriteFile(filepath.Join(docs, "sample.txt"), []byte("CLI integration evidence."), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) []byte {
		t.Helper()
		c := cli.New()
		var out, logs bytes.Buffer
		c.SetOut(&out)
		c.SetErr(&logs)
		c.SetArgs(append([]string{"--home", home}, args...))
		if err := c.Execute(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, logs.String())
		}
		return out.Bytes()
	}
	run("init", agent)
	run("validate", agent)
	run("build", agent, "-t", "reader:1")
	run("inspect", "reader:1")
	b := run("run", "reader:1", "--model", "fixture/document-reader", "--task", "Read", "--mount", docs+":/input:ro", "--allow-tool", "list_files,read_file")
	var result engine.Result
	if err := json.Unmarshal(b, &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "SUCCEEDED" {
		t.Fatal("run failed")
	}
	run("logs", result.RunID)
	run("ps")
}
