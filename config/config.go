package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	// Peer identity
	PeerID     string
	ListenAddr string
	SeedNodes  []string

	// API
	APIAddr string
	MetricsAddr string

	// Security
	AESKey        []byte
	TLSCertFile   string
	TLSKeyFile    string
	TLSCAFile     string

	// Rate limiting
	RateLimitPerMin int

	// Raft consensus
	RaftElectionTimeoutMin time.Duration
	RaftElectionTimeoutMax time.Duration
	RaftHeartbeatInterval  time.Duration

	// Storage
	StorageBackend string
	PostgresDSN    string
	BadgerDBDir    string

	// Logging
	LogLevel  string
	LogFormat string
}

func LoadConfig() (*Config, error) {
	// Required: PEER_ID
	peerID := os.Getenv("PEER_ID")
	if peerID == "" {
		return nil, errors.New("PEER_ID is required")
	}

	// Required: PORT
	port := os.Getenv("PORT")
	if port == "" {
		return nil, errors.New("PORT is required")
	}
	listenAddr := ":" + port

	// Optional: SEED_NODES
	seedNodes := []string{}
	if seeds := os.Getenv("SEED_NODES"); seeds != "" {
		seedNodes = strings.Split(seeds, ",")
		for i := range seedNodes {
			seedNodes[i] = strings.TrimSpace(seedNodes[i])
		}
	}

	// Optional: API_PORT (default 8083)
	apiPort := os.Getenv("API_PORT")
	if apiPort == "" {
		apiPort = "8083"
	}
	apiAddr := ":" + apiPort

	// Optional: METRICS_PORT (default 9090)
	metricsPort := os.Getenv("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "9090"
	}
	metricsAddr := ":" + metricsPort

	// Security: AES_KEY_BASE64 (32 bytes for AES-256)
	aesKeyB64 := os.Getenv("AES_KEY_BASE64")
	if aesKeyB64 == "" {
		return nil, errors.New("AES_KEY_BASE64 is required (32 bytes, base64 encoded)")
	}

	// TLS (optional)
	tlsCertFile := os.Getenv("TLS_CERT_FILE")
	tlsKeyFile := os.Getenv("TLS_KEY_FILE")
	tlsCAFile := os.Getenv("TLS_CA_FILE")

	// Rate limiting
	rateLimit := 100
	if rl := os.Getenv("RATE_LIMIT_PER_MIN"); rl != "" {
		if v, err := strconv.Atoi(rl); err == nil && v > 0 {
			rateLimit = v
		}
	}

	// Raft timeouts
	electionMin := 150 * time.Millisecond
	if v := os.Getenv("RAFT_ELECTION_TIMEOUT_MIN"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			electionMin = time.Duration(ms) * time.Millisecond
		}
	}

	electionMax := 300 * time.Millisecond
	if v := os.Getenv("RAFT_ELECTION_TIMEOUT_MAX"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			electionMax = time.Duration(ms) * time.Millisecond
		}
	}

	heartbeat := 50 * time.Millisecond
	if v := os.Getenv("RAFT_HEARTBEAT_INTERVAL"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			heartbeat = time.Duration(ms) * time.Millisecond
		}
	}

	// Storage
	storageBackend := os.Getenv("STORAGE_BACKEND")
	if storageBackend == "" {
		storageBackend = "memory"
	}
	postgresDSN := os.Getenv("POSTGRES_DSN")
	badgerDBDir := os.Getenv("BADGERDB_DIR")

	// Logging
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	logFormat := os.Getenv("LOG_FORMAT")
	if logFormat == "" {
		logFormat = "json"
	}

	cfg := &Config{
		PeerID:                   "node1",
		ListenAddr:               listenAddr,
		SeedNodes:                seedNodes,
		APIAddr:                  apiAddr,
		MetricsAddr:              metricsAddr,
		RateLimitPerMin:          rateLimit,
		RaftElectionTimeoutMin:   electionMin,
		RaftElectionTimeoutMax:   electionMax,
		RaftHeartbeatInterval:    heartbeat,
		StorageBackend:           storageBackend,
		PostgresDSN:              postgresDSN,
		BadgerDBDir:              badgerDBDir,
		LogLevel:                 logLevel,
		LogFormat:                logFormat,
		TLSCertFile:              tlsCertFile,
		TLSKeyFile:               tlsKeyFile,
		TLSCAFile:                tlsCAFile,
	}

	// Validate required fields
	if cfg.ListenAddr == "" {
		return nil, errors.New("listen address is empty")
	}
	if cfg.APIAddr == "" {
		return nil, errors.New("API address is empty")
	}
	if cfg.RaftElectionTimeoutMin >= cfg.RaftElectionTimeoutMax {
		return nil, errors.New("RAFT_ELECTION_TIMEOUT_MIN must be < RAFT_ELECTION_TIMEOUT_MAX")
	}

	return cfg, nil
}
