package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/artorias742/DTP/trading"
	"github.com/artorias742/DTP/security"
)

func init() {
	// Set AES key for benchmarking (32 bytes base64 encoded)
	os.Setenv("AES_KEY_BASE64", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
}

func main() {
	iterations := 10000
	warmup := 1000

	type result struct {
		Op           string  `json:"op"`
		MeanMs       float64 `json:"mean_ms"`
		MedianMs     float64 `json:"median_ms"`
		P95Ms        float64 `json:"p95_ms"`
		OpsPerSec    float64 `json:"ops_per_sec"`
	}

	var results []result

	// Benchmark helper
	bench := func(name string, fn func()) result {
		// Warmup
		for i := 0; i < warmup; i++ {
			fn()
		}
		times := make([]float64, iterations)
		for i := 0; i < iterations; i++ {
			t0 := time.Now()
			fn()
			times[i] = time.Since(t0).Seconds() * 1000
		}

		// Sort for percentiles
		sorted := make([]float64, len(times))
		copy(sorted, times)
		// Simple sort
		for i := 0; i < len(sorted); i++ {
			for j := i + 1; j < len(sorted); j++ {
				if sorted[j] < sorted[i] {
					sorted[i], sorted[j] = sorted[j], sorted[i]
				}
			}
		}

		sum := 0.0
		for _, t := range times {
			sum += t
		}
		mean := sum / float64(len(times))
		median := sorted[len(sorted)/2]
		p95 := sorted[int(float64(len(sorted))*0.95)]

		return result{
			Op:        name,
			MeanMs:    mean,
			MedianMs:  median,
			P95Ms:     p95,
			OpsPerSec: 1000 / mean,
		}
	}

	// ─── Order Insertion ────────────────────────────────────────────────
	ob := trading.NewOrderBook()
	insertOrder := func() {
		order := trading.NewOrder(
			fmt.Sprintf("order-%d", rand.Intn(1000000)),
			trading.Buy,
			50000+rand.Float64()*1000,
			0.1+rand.Float64(),
		)
		ob.AddOrder(order)
	}
	results = append(results, bench("order_insertion", insertOrder))

	// ─── Order Matching ────────────────────────────────────────────────
	// Pre-fill with some orders
	for i := 0; i < 100; i++ {
		ob.AddOrder(trading.NewOrder(
			fmt.Sprintf("buy-%d", i), trading.Buy, 50000+float64(i%100), 0.1,
		))
		ob.AddOrder(trading.NewOrder(
			fmt.Sprintf("sell-%d", i), trading.Sell, 50000+float64(i%100), 0.1,
		))
	}
	matchOrders := func() {
		ob.MatchOrders()
	}
	results = append(results, bench("order_matching", matchOrders))

	// ─── AES-256 Encryption ────────────────────────────────────────────
	auth, _ := security.NewAuthManager()
	data := make([]byte, 1024)
	rand.Read(data)
	encryptData := func() {
		auth.Encrypt(data)
	}
	results = append(results, bench("aes_encrypt_1kb", encryptData))

	// ─── AES-256 Decryption ────────────────────────────────────────────
	ciphertext, _ := auth.Encrypt(data)
	decryptData := func() {
		auth.Decrypt(ciphertext)
	}
	results = append(results, bench("aes_decrypt_1kb", decryptData))

	// ─── Concurrent Order Insertion ────────────────────────────────────
	concurrentInsert := func() {
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 100; j++ {
					order := trading.NewOrder(
						fmt.Sprintf("concurrent-%d-%d", i, j),
						trading.Buy,
						50000+float64(j),
						0.1,
					)
					ob.AddOrder(order)
				}
			}()
		}
		wg.Wait()
	}
	results = append(results, bench("concurrent_insert_10x100", concurrentInsert))

	// Output JSON
	output, _ := json.MarshalIndent(results, "", "  ")
	fmt.Println(string(output))
}
