package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig_RequiredFields(t *testing.T) {
	os.Setenv("PEER_ID", "test-node")
	os.Setenv("PORT", "8080")
	os.Setenv("AES_KEY_BASE64", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	defer os.Unsetenv("PEER_ID")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("AES_KEY_BASE64")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	if cfg.PeerID != "test-node" {
		t.Errorf("PeerID = %q, want %q", cfg.PeerID, "test-node")
	}
	if cfg.ListenAddr != ":8080" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":8080")
	}
	if len(cfg.AESKey) != 32 {
		t.Errorf("AESKey length = %d, want 32", len(cfg.AESKey))
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	os.Setenv("PEER_ID", "node1")
	os.Setenv("PORT", "8080")
	os.Setenv("AES_KEY_BASE64", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	defer os.Unsetenv("PEER_ID")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("AES_KEY_BASE64")
	os.Unsetenv("API_PORT")
	os.Unsetenv("METRICS_PORT")
	os.Unsetenv("RATE_LIMIT_PER_MIN")
	os.Unsetenv("LOG_LEVEL")
	os.Unsetenv("LOG_FORMAT")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	if cfg.APIAddr != ":8083" {
		t.Errorf("APIAddr = %q, want :8083", cfg.APIAddr)
	}
	if cfg.MetricsAddr != ":9090" {
		t.Errorf("MetricsAddr = %q, want :9090", cfg.MetricsAddr)
	}
	if cfg.RateLimitPerMin != 100 {
		t.Errorf("RateLimitPerMin = %d, want 100", cfg.RateLimitPerMin)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want info", cfg.LogLevel)
	}
	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, want json", cfg.LogFormat)
	}
	if cfg.RaftElectionTimeoutMin != 150*time.Millisecond {
		t.Errorf("RaftElectionTimeoutMin = %v, want 150ms", cfg.RaftElectionTimeoutMin)
	}
	if cfg.RaftElectionTimeoutMax != 300*time.Millisecond {
		t.Errorf("RaftElectionTimeoutMax = %v, want 300ms", cfg.RaftElectionTimeoutMax)
	}
	if cfg.RaftHeartbeatInterval != 50*time.Millisecond {
		t.Errorf("RaftHeartbeatInterval = %v, want 50ms", cfg.RaftHeartbeatInterval)
	}
}

func TestLoadConfig_MissingRequired(t *testing.T) {
	os.Unsetenv("PEER_ID")
	os.Unsetenv("PORT")
	os.Unsetenv("AES_KEY_BASE64")

	_, err := LoadConfig()
	if err == nil {
		t.Error("LoadConfig() should fail without required env vars")
	}
}

func TestLoadConfig_InvalidRaftTimeouts(t *testing.T) {
	os.Setenv("PEER_ID", "node1")
	os.Setenv("PORT", "8080")
	os.Setenv("AES_KEY_BASE64", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	os.Setenv("RAFT_ELECTION_TIMEOUT_MIN", "300")
	os.Setenv("RAFT_ELECTION_TIMEOUT_MAX", "150")
	defer os.Unsetenv("PEER_ID")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("AES_KEY_BASE64")
	defer os.Unsetenv("RAFT_ELECTION_TIMEOUT_MIN")
	defer os.Unsetenv("RAFT_ELECTION_TIMEOUT_MAX")

	_, err := LoadConfig()
	if err == nil {
		t.Error("LoadConfig() should fail when min >= max")
	}
}

func TestLoadConfig_SeedNodes(t *testing.T) {
	os.Setenv("PEER_ID", "node1")
	os.Setenv("PORT", "8080")
	os.Setenv("AES_KEY_BASE64", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	os.Setenv("SEED_NODES", "node1:8080, node2:8081 ,node3:8082")
	defer os.Unsetenv("PEER_ID")
	defer os.Unsetenv("PORT")
	defer os.Unsetenv("AES_KEY_BASE64")
	defer os.Unsetenv("SEED_NODES")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	expected := []string{"node1:8080", "node2:8081", "node3:8082"}
	for i, s := range expected {
		if i >= len(cfg.SeedNodes) || cfg.SeedNodes[i] != s {
			t.Errorf("SeedNodes[%d] = %q, want %q", i, cfg.SeedNodes[i], s)
		}
	}
}
