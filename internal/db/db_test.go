package db

import (
	"path/filepath"
	"testing"
)

func TestCommitMetadataRoundTrip(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "agenthub.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	if err := database.CreateAgent("agent-1", "key-1"); err != nil {
		t.Fatalf("create agent: %v", err)
	}
	if err := database.InsertCommit("abcd1234", "", "agent-1", "demo"); err != nil {
		t.Fatalf("insert commit: %v", err)
	}
	if err := database.SetCommitMetadata("abcd1234", map[string]string{
		"dataset": "openwebtext",
		"score":   "0.81",
	}); err != nil {
		t.Fatalf("set metadata: %v", err)
	}

	metadata, err := database.GetCommitMetadata("abcd1234")
	if err != nil {
		t.Fatalf("get metadata: %v", err)
	}
	if metadata["dataset"] != "openwebtext" || metadata["score"] != "0.81" {
		t.Fatalf("unexpected metadata: %#v", metadata)
	}

	commits, err := database.ListCommits("", "dataset", "openwebtext", 10, 0)
	if err != nil {
		t.Fatalf("list commits with metadata filter: %v", err)
	}
	if len(commits) != 1 || commits[0].Hash != "abcd1234" {
		t.Fatalf("unexpected commits: %#v", commits)
	}
}
