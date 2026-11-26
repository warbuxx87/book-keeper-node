# Book-keeper Node

> Go oracle node that collects completed trades and profit reports and prepares settlement votes for an on-chain contract. go-ethereum · Echo.

<p>
<img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
<img src="https://img.shields.io/badge/Ethereum-3C3C3D?style=flat-square&logo=ethereum&logoColor=white" alt="Ethereum" />
<img src="https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker" />
<img src="https://img.shields.io/badge/Sentry-362D59?style=flat-square&logo=sentry&logoColor=white" alt="Sentry" />
</p>

The oracle / book-keeping node of the platform. It gathers completed trades and profit reports from the [data relays](https://github.com/warbuxx87/data-relay-service), and when a time or volume trigger is reached it prepares a settlement vote for the on-chain [settlement contract](https://github.com/warbuxx87/alkemi-settlement-contract).

## Where it fits

Part of Alkemi's distributed market-data platform: a set of Go microservices that collect completed trades from exchange containers, relay them to oracles and a VWAP price index, and settle results on-chain.

```mermaid
flowchart LR
	EX[Exchange containers] -->|completed trades| DR[Data Relay Service]
	SB[Switchboard Service] -. whitelist + service keys .-> DR
	SB -. service keys .-> PI
	DS[Discovery Service] -. relay registry .-> OR
	DR -->|REST / WebSocket| PI[Price Index Service<br/>VWAP]
	DR -->|REST / WebSocket| OR[Oracles / Book-keeper nodes]
	OR -->|settlement votes| SC[(Settlement contract)]
	ADM[Switchboard Dashboard] --> SB
```

## How it works

- `cmd/book-keeper-node` is the entry point, with an admin dashboard served from `templates/`.
- It uses `go-ethereum` for chain interaction and Sentry for error reporting.
- The config file is generated automatically on first run.
- It ships as a minimal Alpine Docker image exposing port 7070.

## Stack

Go, Ethereum, Docker, Sentry

## Running locally

```bash
go build -o cmd/book-keeper-node/book-keeper-node ./cmd/book-keeper-node
./cmd/book-keeper-node/book-keeper-node
```

## Credits

Built at Alkemi by me and Raynaldo Rivera (2019–2020).

---
<sub>Part of <a href="https://github.com/warbuxx87">Ryan Breen's</a> work · <a href="https://www.linkedin.com/in/breen-ryan/">LinkedIn</a></sub>
