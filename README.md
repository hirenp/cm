# CM - Claude Manager

Manage multiple Claude Code sessions from one dashboard.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Platform](https://img.shields.io/badge/platform-macOS-lightgrey)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  CM - Claude Manager                                                        │
├──────┬────────┬─────────────────┬───────────────────┬──────────┬────────────┤
│  #   │ Status │ Project         │ Branch            │ Activity │ Tokens     │
├──────┼────────┼─────────────────┼───────────────────┼──────────┼────────────┤
│ > 1  │   ●    │ api-gateway     │ fix/rate-limit    │ 1m ago   │ 82.4k      │
│   2  │   ●    │ web-dashboard   │ feat/dark-mode    │ 3m ago   │ 45.1k      │
│   3  │   ●    │ auth-service    │ main              │ 8m ago   │ 23.7k      │
│   4  │   ●    │ mobile-app      │ refactor/nav      │ 12m ago  │ 67.3k      │
│   5  │   ○    │ infra/terraform │ prod-deploy       │ 25m ago  │ 31.2k      │
│   6  │   ●    │ data-pipeline   │ feat/kafka        │ 34m ago  │ 156.8k     │
│   7  │   ○    │ ml-models       │ experiment/v2     │ 1h ago   │ 89.4k      │
│   8  │   ○    │ docs-site       │ main              │ 1h ago   │ 12.1k      │
│   9  │   ●    │ payment-service │ fix/webhook       │ 2h ago   │ 44.9k      │
│  10  │   ○    │ shared-libs     │ bump/deps         │ 3h ago   │ 8.7k       │
│  11  │   ○    │ k8s-configs     │ staging           │ 5h ago   │ 19.3k      │
│  12  │   ○    │ cli-tools       │ feat/autocomplete │ 1d ago   │ 52.6k      │
├──────┴────────┴─────────────────┴───────────────────┴──────────┴────────────┤
│ ~/dev/api-gateway @ fix/rate-limit                                          │
│ Prompt: "Add Redis-based rate limiting with sliding window"                 │
└─────────────────────────────────────────────────────────────────────────────┘
```

- **Status**: ● = running, ○ = stopped
- **Tokens**: Output token count for the session
- **Activity**: Time since last interaction
- **Detail panel**: Shows full path and current prompt for selected row

## Usage

```bash
cm
```

## Controls

| Key | Action |
|-----|--------|
| `j/k` or `↑/↓` | Navigate |
| `Enter` | Jump to session |
| `s` | Start stopped project |
| `/` | Filter, `Esc` to clear |
| `q` | Quit |


## Install

```bash
git clone https://github.com/hpanchasara/cm.git
cd cm && make install
```

## Requirements

- macOS
- iTerm2 or Ghostty terminal
- Claude Code CLI

Want to add support for another terminal? See [CONTRIBUTING.md](CONTRIBUTING.md).

See [DEVELOPMENT.md](DEVELOPMENT.md) for development guide and internals.

## License

MIT - see [LICENSE](LICENSE)
