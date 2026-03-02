# SignalScreener 📡

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Crypto signals screener with technical indicators**

</div>

## Overview

SignalScreener monitors multiple cryptocurrencies and generates trading signals based on technical indicators like RSI, MACD, and price momentum.

## Features

| Feature | Description |
|---------|-------------|
| 📡 **Real-time** | Live price data from Binance |
| 📊 **Indicators** | RSI, MACD, momentum |
| 🔔 **Signals** | BUY/SELL/HOLD with strength |
| 🌐 **REST API** | Full programmatic access |

## Quick Start

```bash
# Run server
go run main.go

# Get all signals
curl http://localhost:8080/api/signals

# Get specific coin
curl http://localhost:8080/api/signals/BTC

# List monitored coins
curl http://localhost:8080/api/coins
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/` | Service info |
| GET | `/health` | Health check |
| GET | `/api/coins` | List monitored coins |
| GET | `/api/signals` | All signals |
| GET | `/api/signals/:symbol` | Single signal |

## Signals

### BUY
- RSI < 30 (oversold)
- Price change > 5%

### SELL
- RSI > 70 (overbought)
- Price change < -5%

### HOLD
- Neutral conditions

## Monitored Coins

BTC, ETH, SOL, BNB, XRP, ADA, DOGE, AVAX, DOT, MATIC

## Architecture

```
signalscreener/
├── main.go       # All-in-one server
├── go.mod
└── README.md
```

## License

MIT License - see [LICENSE](LICENSE)

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>
