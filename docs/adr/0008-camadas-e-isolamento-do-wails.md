# ADR-0008 — Camadas internas e isolamento do Wails

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O Claude Code roda em WSL/Linux. No Linux, compilar código que importa o Wails exige CGO, GTK e WebKit. O alvo é Windows, onde o Wails v3 compila em Go puro. Queremos TDD rápido em qualquer ambiente.

## Decisão
- Layout Go padrão: `main.go` na raiz e o restante em `internal/`, com pacotes fixos: `clock`, `domain`, `tracker`, `storage`, `idle`, `desktop`.
- **Interfaces no consumidor**: `tracker.Repository` e `tracker.Notifier`, `desktop.Tracker` e `desktop.EventEmitter`, `idle.Detector` e `idle.Handler`.
- **Nenhum pacote de `internal/` importa Wails.** O adaptador de eventos do Wails e a bandeja ficam em `package main`.
- As regras de dependência são verificadas automaticamente (`go list` + `estrutura.json`).
- `package main` é verificado com `GOOS=windows go vet` e `go build`.

## Consequências
- `go test ./internal/...` roda no WSL sem dependências nativas.
- `main.go` e `tray.go` não têm teste automatizado: ficam finos, só com composição, e são validados manualmente no Windows.
