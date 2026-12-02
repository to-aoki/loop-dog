package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type event struct {
	SessionID  string          `json:"sessionId"`
	AgentID    string          `json:"agentId"`
	Cwd        string          `json:"cwd"`
	ToolName   string          `json:"toolName"`
	ToolArgs   json.RawMessage `json:"toolArgs"`
	ToolResult *struct {
		ResultType string  `json:"resultType"`
		Text       *string `json:"textResultForLlm"`
	} `json:"toolResult"`
	Response *string `json:"response"`
}
type state struct {
	History   []string  `json:"history"`
	Completed *[]string `json:"completed,omitempty"`
	Blocked   bool      `json:"blocked"`
	Updated   int64     `json:"updated"`
}

func digest(b []byte) string   { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func fingerprint(v any) string { b, _ := json.Marshal(v); return digest(b) }

// Zero preserves the historical defaults: three short cycles and two long ones.
func repeated(h []string, configured int) bool {
	for size := 1; size*2 <= len(h); size++ {
		n := 2
		if size <= 2 {
			n = 3
		}
		if configured != 0 {
			n = configured
		}
		if size*n > len(h) {
			continue
		}
		t := h[len(h)-size*n:]
		match := true
		for i, v := range t {
			if v == "" || v != t[i%size] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
func repeatCount() int {
	file := os.Getenv("LOOP_DOG_CONFIG")
	if file == "" {
		executable, err := os.Executable()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Loop Dog config:", err)
			return 0
		}
		file = filepath.Join(filepath.Dir(executable), "config.json")
	}
	b, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Loop Dog config:", err, "(using defaults)")
		return 0
	}
	var config struct {
		RepeatCount *int `json:"repeatCount"`
	}
	if err = json.Unmarshal(b, &config); err != nil {
		fmt.Fprintln(os.Stderr, "Loop Dog config:", err, "(using defaults)")
		return 0
	}
	if config.RepeatCount == nil {
		return 0
	}
	if *config.RepeatCount < 2 || *config.RepeatCount > 200 {
		fmt.Fprintln(os.Stderr, "Loop Dog config: repeatCount must be between 2 and 200 (using defaults)")
		return 0
	}
	return *config.RepeatCount
}
func appendHistory(h []string, v string) []string {
	if len(h) >= 200 {
		h = h[len(h)-199:]
	}
	return append(h, v)
}
func tracked(s string) bool {
	switch strings.ToLower(s) {
	case "view", "read", "read_file", "readfile", "grep", "rg", "glob", "search", "file_search", "grep_search", "semantic_search", "bash", "powershell", "terminal", "run_in_terminal":
		return true
	}
	return false
}

const reason = "Loop Dog: repeated tool call detected. Stop using tools, return your partial findings and the blocked loop to the parent agent now."

func run(e event) (map[string]any, error) {
	out := map[string]any{}
	if e.SessionID == "" || e.AgentID == "" {
		return out, nil
	}
	stop := e.Response != nil && e.ToolName == ""
	if !stop && (e.ToolName == "" || len(e.ToolArgs) == 0) {
		return out, nil
	}
	root := os.Getenv("LOOP_DOG_STATE_DIR")
	if root == "" {
		root = filepath.Join(os.TempDir(), "copilot-loop-dog-go")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return out, err
	}
	key := fingerprint([]string{e.Cwd, e.SessionID, e.AgentID})
	lock := filepath.Join(root, key+".lock")
	file := filepath.Join(root, key+".json")
	// Exclusive lock file serializes simultaneous hooks. A stale lock is removed after 30 seconds.
	deadline := time.Now().Add(1500 * time.Millisecond)
	acquired := false
	for time.Now().Before(deadline) {
		f, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			f.Close()
			acquired = true
			break
		}
		if !os.IsExist(err) {
			return out, err
		}
		if s, err := os.Stat(lock); err == nil && time.Since(s.ModTime()) > 30*time.Second {
			_ = os.Remove(lock)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !acquired {
		return out, nil
	}
	defer os.Remove(lock)
	s := state{}
	if b, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(b, &s)
	} else if !os.IsNotExist(err) {
		return out, err
	}
	now := time.Now().UnixMilli()
	if now-s.Updated > int64(30*time.Minute/time.Millisecond) {
		s = state{}
	}
	if stop {
		if s.Blocked {
			out["modifiedResponse"] = *e.Response + "\n\n[Loop Dog] This subagent was stopped from using tools because a repeated tool-call loop was detected. Do not resume or reassign this same subagent. If it is still running and the host provides a cancel/kill operation, cancel it; otherwise treat it as finished and continue using its partial results or delegate a revised task."
		}
		return out, nil
	}
	var args any
	if err := json.Unmarshal(e.ToolArgs, &args); err != nil {
		return out, err
	}
	call := fingerprint([]any{strings.ToLower(e.ToolName), args})
	count := repeatCount()
	if e.ToolResult != nil {
		h := []string{}
		if s.Completed != nil {
			h = *s.Completed
		}
		item := ""
		if tracked(e.ToolName) && e.ToolResult.ResultType == "success" && e.ToolResult.Text != nil {
			item = fingerprint([]string{call, digest([]byte(*e.ToolResult.Text))})
		}
		h = appendHistory(h, item)
		s.Completed = &h
		s.Blocked = s.Blocked || repeated(h, count)
	} else {
		if s.Blocked {
			return map[string]any{"permissionDecision": "deny", "permissionDecisionReason": reason}, nil
		}
		item := ""
		if tracked(e.ToolName) {
			item = call
		}
		s.History = appendHistory(s.History, item)
		s.Blocked = s.Completed == nil && repeated(s.History, count)
		if s.Blocked {
			out = map[string]any{"permissionDecision": "deny", "permissionDecisionReason": reason}
		}
	}
	s.Updated = now
	b, err := json.Marshal(s)
	if err != nil {
		return out, err
	}
	if err = os.WriteFile(file, b, 0600); err != nil {
		return map[string]any{}, err
	}
	return out, nil
}
func main() {
	out := map[string]any{}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 32<<20))
	if err == nil {
		var e event
		err = json.Unmarshal(b, &e)
		if err == nil {
			out, err = run(e)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Loop Dog unavailable:", err)
	}
	b, err = json.Marshal(out)
	if err != nil {
		b = []byte("{}")
	}
	fmt.Print(string(b))
}
