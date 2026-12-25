# FasoHub Socialite Providers for Laravel Go (`socialite-providers-go`)

> Gestionnaire extensible de fournisseurs OAuth2 / OIDC pour Laravel Go — port idiomatique de `socialiteproviders/manager`.

[![Priorité](https://img.shields.io/badge/priorit%C3%A9-P3-blue)](https://github.com/FasoHub/ecosystem)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-green.svg)](LICENSE)

## À propos

`socialite-providers-go` fait partie de l’écosystème [FasoHub](https://github.com/FasoHub/ecosystem). Il porte les fonctionnalités de `socialiteproviders/manager` vers **Laravel Go**.

- Dépôt Rust frère : [`FasoHub/socialite-providers-rs`](https://github.com/FasoHub/socialite-providers-rs)
- Roadmap globale : [`FasoHub/ecosystem`](https://github.com/FasoHub/ecosystem)
- Suivi de parité : [`docs/parity.md`](docs/parity.md)

## Installation

```bash
go get github.com/fasohub/socialite-providers-go
```

## Compatibilité

| `socialite-providers-go` | Laravel Go | Référence Laravel PHP |
|---|---|---|
| `0.1.x` (en préparation) | `0.4.x` | `11.x`, `12.x` (`socialiteproviders/manager`) |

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
