# FasoHub MCP for Laravel Go (`mcp-go`)

> Implémentation Model Context Protocol (serveurs, outils, ressources, prompts) pour Laravel Go — port idiomatique de `laravel/mcp`.

[![Priorité](https://img.shields.io/badge/priorit%C3%A9-P3-blue)](https://github.com/FasoHub/ecosystem)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-green.svg)](LICENSE)

## À propos

`mcp-go` fait partie de l’écosystème [FasoHub](https://github.com/FasoHub/ecosystem). Il porte les fonctionnalités de `laravel/mcp` vers **Laravel Go**.

- Dépôt Rust frère : [`FasoHub/mcp-rs`](https://github.com/FasoHub/mcp-rs)
- Roadmap globale : [`FasoHub/ecosystem`](https://github.com/FasoHub/ecosystem)
- Suivi de parité : [`docs/parity.md`](docs/parity.md)

## Installation

```bash
go get github.com/fasohub/mcp-go
```

## Compatibilité

| `mcp-go` | Laravel Go | Référence Laravel PHP |
|---|---|---|
| `0.1.x` (en préparation) | `0.4.x` | `11.x`, `12.x` (`laravel/mcp`) |

## Développement local

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Contribuer & Sécurité

Consulte [CONTRIBUTING.md](CONTRIBUTING.md) et [SECURITY.md](SECURITY.md).

## Licence

Distribué sous licence [MIT](LICENSE).
