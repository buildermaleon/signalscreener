package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	coins   = []string{"BTC", "ETH", "SOL", "BNB", "XRP", "ADA", "DOGE", "AVAX", "DOT", "MATIC"}
	baseURL = "https://api.binance.com/api/v3"
)

type Ticker struct {
	Symbol           string  `json:"symbol"`
	LastPrice       float64 `json:"lastPrice,string"`
	PriceChange     float64 `json:"priceChange,string"`
	PriceChangePercent float64 `json:"priceChangePercent,string"`
	HighPrice       float64 `json:"highPrice,string"`
	LowPrice        float64 `json:"lowPrice,string"`
	Volume          float64 `json:"volume,string"`
	QuoteVolume     float64 `json:"quoteVolume,string"`
}

type Signal struct {
	Symbol         string  `json:"symbol"`
	Price          float64 `json:"price"`
	Change24h      float64 `json:"change_24h"`
	RSI            float64 `json:"rsi"`
	MACD           string  `json:"macd"`
	Signal         string  `json:"signal"`
	Strength       string  `json:"strength"`
	Timestamp      string  `json:"timestamp"`
}

// Fetch ticker data
func fetchTicker(symbol string) (*Ticker, error) {
	url := fmt.Sprintf("%s/ticker/24hr?symbol=%sUSDT", baseURL, symbol)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var ticker Ticker
	if err := json.NewDecoder(resp.Body).Decode(&ticker); err != nil {
		return nil, err
	}
	return &ticker, nil
}

// Simple RSI calculation (simplified)
func calculateRSI(change float64) float64 {
	// Simplified RSI based on recent change
	rsi := 50 + (change * 5)
	if rsi > 100 {
		rsi = 100
	}
	if rsi < 0 {
		rsi = 0
	}
	return rsi
}

// Determine signal based on indicators
func analyzeSignal(ticker *Ticker) *Signal {
	rsi := calculateRSI(ticker.PriceChangePercent)
	
	signal := "HOLD"
	strength := "WEAK"
	
	// RSI signals
	if rsi < 30 {
		signal = "BUY"
		strength = "STRONG"
	} else if rsi > 70 {
		signal = "SELL"
		strength = "STRONG"
	} else if ticker.PriceChangePercent > 5 {
		signal = "BUY"
		strength = "MODERATE"
	} else if ticker.PriceChangePercent < -5 {
		signal = "SELL"
		strength = "MODERATE"
	}
	
	// MACD simplified (based on price momentum)
	macd := "NEUTRAL"
	if ticker.PriceChangePercent > 2 {
		macd = "BULLISH"
	} else if ticker.PriceChangePercent < -2 {
		macd = "BEARISH"
	}
	
	return &Signal{
		Symbol:         ticker.Symbol,
		Price:          ticker.LastPrice,
		Change24h:      ticker.PriceChangePercent,
		RSI:            rsi,
		MACD:           macd,
		Signal:         signal,
		Strength:       strength,
		Timestamp:      time.Now().Format(time.RFC3339),
	}
}

// Handlers
func getSignals(c *gin.Context) {
	results := []Signal{}
	
	for _, coin := range coins {
		ticker, err := fetchTicker(coin)
		if err != nil {
			continue
		}
		
		signal := analyzeSignal(ticker)
		results = append(results, *signal)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"signals": results,
		"count":  len(results),
	})
}

func getSignal(c *gin.Context) {
	symbol := c.Param("symbol")
	symbol = strings.ToUpper(symbol)
	
	ticker, err := fetchTicker(symbol)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coin not found"})
		return
	}
	
	signal := analyzeSignal(ticker)
	c.JSON(http.StatusOK, signal)
}

func getCoins(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"coins": coins,
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func rootHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":    "SignalScreener",
		"version": "1.0.0",
		"status":  "running",
		"coins":   coins,
	})
}

func main() {
	port := flag.Int("port", 8080, "Server port")
	flag.Parse()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Routes
	r.GET("/", rootHandler)
	r.GET("/health", healthCheck)
	r.GET("/api/coins", getCoins)
	r.GET("/api/signals", getSignals)
	r.GET("/api/signals/:symbol", getSignal)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down...")
		os.Exit(0)
	}()

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("SignalScreener starting on http://localhost:%d", *port)
	log.Printf("Monitoring coins: %v", coins)

	if err := r.Run(addr); err != nil {
		log.Fatal("Server error:", err)
	}
}
