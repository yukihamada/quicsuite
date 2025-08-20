# QuicSuite - Secure Local-First AI Infrastructure

QuicSuite integrates QuicPair and QUIVer to create a unified, secure, and privacy-focused AI inference platform.

## Architecture Overview

```
[iPhone App]
   │  E2E (Noise over WebRTC)
   ▼
[QuicPair (macOS App)]
   │  UDS/mTLS (localhost)
   │  └─> [Local Inference] ← (Ollama/llama.cpp/Metal)
   │
   └─> [QUIVer-provider Daemon] ── libp2p(QUIC/WebRTC) ── P2P Network
```

## Key Features

- **Privacy-First**: Local inference by default, E2E encryption
- **Ultra-Low Latency**: <150ms TTFT target for local, <300ms for P2P
- **Secure Integration**: UDS + mTLS for inter-process communication
- **Flexible Modes**: Private-only (default), Friends/Allowlist, Public Market
- **Easy Installation**: Single installer for all components

## Security Model

1. **Identity Management**: Root key in Keychain with HKDF-derived app keys
2. **Pairing**: QR-based Noise IKpsk2 protocol
3. **Process Isolation**: Sandboxed inference with container runtime
4. **Supply Chain**: Code signing, notarization, and Sigstore/Cosign

## Quick Start

```bash
# Install via Homebrew
brew tap quicsuite/tap
brew install quicsuite

# Or download DMG from releases
open QuicSuite.dmg
```

## Components

- **quicpair-app/**: macOS/iOS native app (Swift/SwiftUI)
- **quicpair-backend/**: Local API server (Go)
- **quiver-provider/**: P2P provider daemon (Go)
- **shared/**: Common crypto, API definitions, config
- **packaging/**: Installers and distribution
- **landing-page/**: Marketing website for Cloudflare Pages

## Development

```bash
# Build all components
make build

# Run tests
make test

# Create release
make release
```

## License

MIT License - See LICENSE file for details