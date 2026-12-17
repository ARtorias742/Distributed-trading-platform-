package trading

import (
	"testing"
)

func TestNewOrder(t *testing.T) {
	o := NewOrder("test-123", Buy, 50000.0, 0.1)
	if o.ID != "test-123" {
		t.Errorf("ID = %q, want test-123", o.ID)
	}
	if o.Type != Buy {
		t.Errorf("Type = %v, want Buy", o.Type)
	}
	if o.Price != 50000.0 {
		t.Errorf("Price = %v, want 50000.0", o.Price)
	}
	if o.Quantity != 0.1 {
		t.Errorf("Quantity = %v, want 0.1", o.Quantity)
	}
	if o.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
}

func TestOrderBook_AddOrder(t *testing.T) {
	ob := NewOrderBook()
	
	buy := NewOrder("buy-1", Buy, 50000.0, 0.5)
	sell := NewOrder("sell-1", Sell, 50000.0, 0.3)
	
	ob.AddOrder(buy)
	ob.AddOrder(sell)
	
	// Check orders were added
	buyOrders := ob.GetBuyOrders()
	sellOrders := ob.GetSellOrders()
	
	if len(buyOrders) != 1 {
		t.Errorf("Buy orders = %d, want 1", len(buyOrders))
	}
	if len(sellOrders) != 1 {
		t.Errorf("Sell orders = %d, want 1", len(sellOrders))
	}
}

func TestOrderBook_MatchOrders_Basic(t *testing.T) {
	ob := NewOrderBook()
	
	// Add matching buy and sell
	buy := NewOrder("buy-1", Buy, 50000.0, 0.5)
	sell := NewOrder("sell-1", Sell, 50000.0, 0.3)
	
	ob.AddOrder(buy)
	ob.AddOrder(sell)
	
	trades := ob.MatchOrders()
	
	if len(trades) != 1 {
		t.Errorf("Trades = %d, want 1", len(trades))
		return
	}
	
	trade := trades[0]
	if trade.BuyOrderID != "buy-1" {
		t.Errorf("BuyOrderID = %q, want buy-1", trade.BuyOrderID)
	}
	if trade.SellOrderID != "sell-1" {
		t.Errorf("SellOrderID = %q, want sell-1", trade.SellOrderID)
	}
	if trade.Price != 50000.0 {
		t.Errorf("Trade price = %v, want 50000.0", trade.Price)
	}
	if trade.Quantity != 0.3 {
		t.Errorf("Trade quantity = %v, want 0.3", trade.Quantity)
	}
}

func TestOrderBook_MatchOrders_PartialFill(t *testing.T) {
	ob := NewOrderBook()
	
	// Buy 1.0, Sell 0.3 -> partial fill
	buy := NewOrder("buy-1", Buy, 50000.0, 1.0)
	sell := NewOrder("sell-1", Sell, 50000.0, 0.3)
	
	ob.AddOrder(buy)
	ob.AddOrder(sell)
	
	trades := ob.MatchOrders()
	
	if len(trades) != 1 {
		t.Errorf("Trades = %d, want 1", len(trades))
		return
	}
	
	// Check remaining buy order quantity
	buyOrders := ob.GetBuyOrders()
	if len(buyOrders) != 1 {
		t.Errorf("Remaining buy orders = %d, want 1", len(buyOrders))
	}
	if buyOrders[0].Quantity != 0.7 {
		t.Errorf("Remaining buy quantity = %v, want 0.7", buyOrders[0].Quantity)
	}
	
	// Sell order should be fully consumed
	sellOrders := ob.GetSellOrders()
	if len(sellOrders) != 0 {
		t.Errorf("Sell orders should be 0, got %d", len(sellOrders))
	}
}

func TestOrderBook_PriceTimePriority(t *testing.T) {
	ob := NewOrderBook()
	
	// Add multiple buys at different prices
	ob.AddOrder(NewOrder("buy-low", Buy, 49900.0, 0.1))
	ob.AddOrder(NewOrder("buy-high", Buy, 50100.0, 0.1))
	ob.AddOrder(NewOrder("buy-mid", Buy, 50000.0, 0.1))
	
	buyOrders := ob.GetBuyOrders()
	
	// Should be sorted: highest price first, then earliest timestamp
	if len(buyOrders) != 3 {
		t.Fatalf("Buy orders = %d, want 3", len(buyOrders))
	}
	if buyOrders[0].ID != "buy-high" {
		t.Errorf("First should be buy-high (highest price), got %s", buyOrders[0].ID)
	}
	if buyOrders[1].ID != "buy-mid" {
		t.Errorf("Second should be buy-mid, got %s", buyOrders[1].ID)
	}
	if buyOrders[2].ID != "buy-low" {
		t.Errorf("Third should be buy-low, got %s", buyOrders[2].ID)
	}
}

func TestOrderBook_NoMatchWhenSpread(t *testing.T) {
	ob := NewOrderBook()
	
	// Buy at 49900, Sell at 50100 -> no match
	buy := NewOrder("buy-1", Buy, 49900.0, 0.5)
	sell := NewOrder("sell-1", Sell, 50100.0, 0.3)
	
	ob.AddOrder(buy)
	ob.AddOrder(sell)
	
	trades := ob.MatchOrders()
	
	if len(trades) != 0 {
		t.Errorf("Trades = %d, want 0 (spread)", len(trades))
	}
}
