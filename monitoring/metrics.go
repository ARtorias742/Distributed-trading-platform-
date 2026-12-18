package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dtp_http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// Trading metrics
	TradesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_trades_total",
			Help: "Total number of trades executed",
		},
		[]string{"symbol", "side", "status"}, // buy/sell, success/failed/rejected
	)

	TradeVolume = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dtp_trade_volume",
			Help:    "Trade volume in base currency",
			Buckets: prometheus.ExponentialBuckets(10, 2, 10), // 10, 20, 40, 80, ...
		},
		[]string{"symbol"},
	)

	TradeLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dtp_trade_latency_seconds",
			Help:    "Trade execution latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"symbol"},
	)

	// P2P Network metrics
	PeerConnections = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "dtp_peer_connections",
			Help: "Number of active peer connections",
		},
		[]string{"status"}, // connected, disconnected, connecting
	)

	MessagesReceived = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_messages_received_total",
			Help: "Total messages received from peers",
		},
		[]string{"type"}, // block, transaction, consensus, etc.
	)

	MessagesSent = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_messages_sent_total",
			Help: "Total messages sent to peers",
		},
		[]string{"type"},
	)

	MessageLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "dtp_message_latency_seconds",
			Help:    "Message propagation latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"type"},
	)

	// Consensus metrics
	ConsensusRoundsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_consensus_rounds_total",
			Help: "Total consensus rounds",
		},
		[]string{"status"}, // success, failed, timeout
	)

	ConsensusDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "dtp_consensus_duration_seconds",
			Help:    "Consensus round duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
	)

	// Order book metrics
	OrderBookDepth = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "dtp_order_book_depth",
			Help: "Number of orders at each price level",
		},
		[]string{"symbol", "side"}, // buy/sell
	)

	OpenOrders = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "dtp_open_orders",
			Help: "Number of open orders",
		},
		[]string{"symbol"},
	)

	// System metrics
	ActiveGoroutines = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "dtp_active_goroutines",
			Help: "Number of active goroutines",
		},
	)

	MemoryUsage = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "dtp_memory_usage_bytes",
			Help: "Current memory usage in bytes",
		},
	)

	// Recovery metrics
	RecoveryAttempts = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "dtp_recovery_attempts_total",
			Help: "Total recovery attempts",
		},
		[]string{"status"}, // success, failed
	)

	RecoveryDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "dtp_recovery_duration_seconds",
			Help:    "Recovery operation duration",
			Buckets: prometheus.DefBuckets,
		},
	)