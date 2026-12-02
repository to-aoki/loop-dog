package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepeated(t *testing.T) {
	for _, tc := range []struct {
		values []string
		want   bool
	}{
		{[]string{"a", "a", "a"}, true}, {[]string{"a", "b", "a", "b"}, false},
		{[]string{"a", "b", "c", "a", "b", "c"}, true},
		{[]string{"a", "b", "c", "", "a", "b", "c"}, false},
	} {
		if got := repeated(tc.values, 0); got != tc.want {
			t.Fatalf("repeated(%v) = %v", tc.values, got)
		}
	}
}
func TestConfiguredRepeatCount(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("LOOP_DOG_CONFIG", file)
	if err := os.WriteFile(file, []byte(`{"repeatCount":4}`), 0600); err != nil {
		t.Fatal(err)
	}
	n := repeatCount()
	if n != 4 || repeated([]string{"a", "a", "a"}, n) || !repeated([]string{"a", "a", "a", "a"}, n) {
		t.Fatal("configured threshold ignored")
	}
	if repeated([]string{"a", "b", "c", "a", "b", "c"}, n) || !repeated([]string{"a", "b", "c", "a", "b", "c", "a", "b", "c", "a", "b", "c"}, n) {
		t.Fatal("cycle threshold ignored")
	}
	if err := os.WriteFile(file, []byte(`{"repeatCount":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if repeatCount() != 0 {
		t.Fatal("invalid threshold must use defaults")
	}
}
func TestResultsAndParent(t *testing.T) {
	t.Setenv("LOOP_DOG_STATE_DIR", t.TempDir())
	e := event{SessionID: "s", AgentID: "a", Cwd: "/test", ToolName: "view", ToolArgs: json.RawMessage(`{"path":"test"}`)}
	value := "same"
	for i := 0; i < 3; i++ {
		out, err := run(e)
		if err != nil || len(out) != 0 {
			t.Fatalf("pre: %v %v", out, err)
		}
		post := e
		post.ToolResult = &struct {
			ResultType string  `json:"resultType"`
			Text       *string `json:"textResultForLlm"`
		}{"success", &value}
		if _, err = run(post); err != nil {
			t.Fatal(err)
		}
	}
	out, err := run(e)
	if err != nil || out["permissionDecision"] != "deny" {
		t.Fatalf("deny: %v %v", out, err)
	}
	response := "partial"
	out, err = run(event{SessionID: "s", AgentID: "a", Cwd: "/test", Response: &response})
	if err != nil || !strings.Contains(out["modifiedResponse"].(string), "Loop Dog") {
		t.Fatalf("stop: %v %v", out, err)
	}
}
func TestChangedResults(t *testing.T) {
	t.Setenv("LOOP_DOG_STATE_DIR", t.TempDir())
	e := event{SessionID: "s", AgentID: "b", ToolName: "view", ToolArgs: json.RawMessage(`{}`)}
	for _, v := range []string{"1", "2", "3", "4"} {
		out, err := run(e)
		if err != nil || len(out) != 0 {
			t.Fatalf("pre: %v %v", out, err)
		}
		post := e
		post.ToolResult = &struct {
			ResultType string  `json:"resultType"`
			Text       *string `json:"textResultForLlm"`
		}{"success", &v}
		if _, err = run(post); err != nil {
			t.Fatal(err)
		}
	}
}
