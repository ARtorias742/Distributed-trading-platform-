package api

import (
	"context"
	"net/http"
	"time"

	"github.com/artorias742/DTP/monitoring"
	"github.com/artorias742/DTP/network"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

type Server struct {
	peer       *network.Peer
	router     *gin.Engine
	httpServer *http.Server
	validator  *validator.Validate
}

func NewServer(peer *network.Peer) *Server {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(monitoring.MetricsMiddleware())

	server := &Server{
		peer:      peer,
		router:    router,
		validator: validator.New(),
	}

	server.setupRoutes()
	return server
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", s.healthCheck)
	s.router.GET("/ready", s.readinessCheck)

	// Metrics
	s.router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1
	v1 := s.router.Group("/api/v1")
	{
		// Trading endpoints
		v1.POST("/orders", s.createOrder)
		v1.GET("/orders", s.listOrders)
		v1.GET("/orders/:id", s.getOrder)
		v1.DELETE("/orders/:id", s.cancelOrder)

		// Market data
		v1.GET("/markets", s.listMarkets)
		v1.GET("/markets/:symbol/ticker", s.getTicker)
		v1.GET("/markets/:symbol/orderbook", s.getOrderBook)
		v1.GET("/markets/:symbol/trades", s.getRecentTrades)
		v1.GET("/markets/:symbol/candles", s.getCandles)

		// Account
		v1.GET("/account/balance", s.getBalance)
		v1.GET("/account/positions", s.getPositions)
		v1.GET("/account/history", s.getTradeHistory)

		// P2P Network
		v1.GET("/peers", s.listPeers)
		v1.POST("/peers/connect", s.connectPeer)

		// Consensus
		v1.GET("/consensus/status", s.getConsensusStatus)
	}

	// WebSocket for real-time updates
	s.router.GET("/ws", s.handleWebSocket)
}

func (s *Server) Start() {
	addr := ":8080"
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Info().Str("addr", addr).Msg("Starting API server")
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("API server failed")
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// Handlers

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

func (s *Server) readinessCheck(c *gin.Context) {
	// Check peer connectivity, database, etc.
	ready := s.peer != nil && s.peer.IsConnected()
	if ready {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
	}
}

func (s * Server) createOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.validator.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Submit order to matching engine
	orderID := "ord_" + generateID()
	
	c.JSON(http.StatusCreated, CreateOrderResponse{
		OrderID:   orderID,
		Status:    "pending",
		Timestamp: time.Now().Unix(),
	})
}

func (s *Server) listOrders(c *gin.Context) {
	// TODO: Query orders from storage
	c.JSON(http.StatusOK, gin.H{"orders": []interface{}{}})
}

func (s *Server) getOrder(c *gin.Context) {
	id := c.Param("id")
	// TODO: Query order by ID
	c.JSON(http.StatusOK, gin.H{"id": id, "status": "filled"})
}

func (s *Server) cancelOrder(c *gin.Context) {
	id := c.Param("id")
	// TODO: Cancel order
	c.JSON(http.StatusOK, gin.H{"id": id, "status": "cancelled"})
}

func (s *Server) listMarkets(c *gin.Context) {
	// TODO: Return list of available markets
	c.JSON(http.StatusOK, gin.H{"markets": []interface{}{}})
}

func (s *Server) getTicker(c *gin.Context) {
	symbol := c.Param("symbol")
	// TODO: Get ticker for symbol
	c.JSON(http.StatusOK, gin.H{
		"symbol":    symbol,
		"price":     "0",
		"change_24h": "0",
		"volume_24h": "0",
	})
}

func (s *Server) getOrderBook(c *gin.Context) {
	symbol := c.Param("symbol")
	// TODO: Get order book
	c.JSON(http.StatusOK, gin.H{
		"symbol": symbol,
		"bids":   [][]string{},
		"asks":   [][]string{},
	})
}

func (s *Server) getRecentTrades(c *gin.Context) {
	symbol := c.Param("symbol")
	// TODO: Get recent trades
	c.JSON(http.StatusOK, gin.H{"trades": []interface{}{}})
}

func (s *Server) getCandles(c *gin.Context) {
	symbol := c.Param("symbol")
	interval := c.DefaultQuery("interval", "1m")
	limit := c.DefaultQuery("limit", "100")
	// TODO: Get candles
	c.JSON(http.StatusOK, gin.H{
		"symbol":   symbol,
		"interval": interval,
		"candles":  []interface{}{},
	})
}

func (s *Server) getBalance(c *gin.Context) {
	// TODO: Get account balance
	c.JSON(http.StatusOK, gin.H{"balance": "0"})
}

func (s *Server) getPositions(c *gin.Context) {
	// TODO: Get positions
	c.JSON(http.StatusOK, gin.H{"positions": []interface{}{}})
}

func (s *Server) getTradeHistory(c *gin.Context) {
	// TODO: Get trade history
	c.JSON(http.StatusOK, gin.H{"trades": []interface{}{}})
}

func (s *Server) listPeers(c *gin.Context) {
	peers := s.peer.GetPeers()
	c.JSON(http.StatusOK, gin.H{"peers": peers})
}

func (s *Server) connectPeer(c *gin.Context) {
	var req ConnectPeerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.peer.ConnectPeer(req.Address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "connected"})
}

func (s *Server) getConsensusStatus(c *gin.Context) {
	// TODO: Get consensus status
	c.JSON(http.StatusOK, gin.H{
		"state":       "synced",
		"block_height": 0,
		"peers":       0,
	})
}

func (s *Server) handleWebSocket(c *gin.Context) {
	// TODO: Implement WebSocket for real-time updates
	c.JSON(http.StatusNotImplemented, gin.H{"error": "WebSocket not implemented yet"})
}

// Request/Response types

type CreateOrderRequest struct {
	Symbol   string  `json:"symbol" validate:"required"`
	Side     string  `json:"side" validate:"required,oneof=buy sell"`
	Type     string  `json:"type" validate:"required,oneof=market limit stop"`
	Quantity float64 `json:"quantity" validate:"required,gt=0"`
	Price    float64 `json:"price" validate:"required_if=Type limit"`
}

type CreateOrderResponse struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
}

type ConnectPeerRequest struct {
	Address string `json:"address" validate:"required"`
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}