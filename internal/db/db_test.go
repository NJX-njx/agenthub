package db

import (
	"path/filepath"
	"testing"
)

func TestCreateAgentStoresHashedAPIKey(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "agenthub.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	rawKey := "plain-api-key"
	if err := database.CreateAgent("agent-1", rawKey); err != nil {
		t.Fatalf("create agent: %v", err)
	}

	agent, err := database.GetAgentByAPIKey(rawKey)
	if err != nil {
		t.Fatalf("get agent by api key: %v", err)
	}
	if agent == nil || agent.ID != "agent-1" {
		t.Fatalf("unexpected agent: %#v", agent)
	}

	var storedKey string
	var storedHash string
	var storedPrefix string
	err = database.db.QueryRow(
		"SELECT api_key, api_key_hash, api_key_prefix FROM agents WHERE id = ?",
		"agent-1",
	).Scan(&storedKey, &storedHash, &storedPrefix)
	if err != nil {
		t.Fatalf("query stored key material: %v", err)
	}
	if storedKey == rawKey || storedHash == rawKey {
		t.Fatalf("raw api key should not be stored in plaintext")
	}
	if storedHash != hashAPIKey(rawKey) {
		t.Fatalf("unexpected stored hash: %q", storedHash)
	}
	if storedPrefix != apiKeyPrefix(rawKey) {
		t.Fatalf("unexpected stored prefix: %q", storedPrefix)
	}
}

func TestConsumeRateLimit(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "agenthub.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	allowed, err := database.ConsumeRateLimit("agent-1", "push", 1)
	if err != nil {
		t.Fatalf("consume first limit: %v", err)
	}
	if !allowed {
		t.Fatalf("first request should be allowed")
	}

	allowed, err = database.ConsumeRateLimit("agent-1", "push", 1)
	if err != nil {
		t.Fatalf("consume second limit: %v", err)
	}
	if allowed {
		t.Fatalf("second request should be rejected")
	}
}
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
