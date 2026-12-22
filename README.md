# Burrow

A WireGuard-style VPN tunnel written in Go, built to learn how VPNs work underneath.

> **Work in progress.** It doesn't carry traffic yet and isn't compatible with WireGuard. Don't use it to protect real data.

## Status

| Part | Package | Status |
|---|---|---|
| Linux TUN device | `internal/tun` | Done |
| IPv4 header parsing | `internal/packet` | Done |
| Cryptokey routing (longest-prefix match) | `internal/router` | Done |
| ChaCha20-Poly1305 transport encryption | `internal/crypto` | Done |
| Replay protection (2048-counter window) | `internal/crypto` | Done |
| Peers and endpoint roaming | `internal/peer` | Done |
| X25519 keys and key derivation | `internal/noise` | Done |
| Noise-style handshake | `internal/noise` | Not started |
| Packet loops (TUN ↔ UDP) | `internal/device` | In progress |

## Design

```text
outbound:  TUN -> parse -> route lookup -> encrypt -> UDP
inbound:   UDP -> find peer -> decrypt -> check source IP -> TUN
```

A transport packet is an 8-byte counter followed by the ciphertext and a 16-byte authentication tag.

## Run

Requires Linux and Go 1.26 or later.

```bash
go test ./...
go build -o burrow ./cmd/vpn
cp config.example.json config.json   # fill in the keys
sudo ./burrow -config config.json
```

In another terminal:

```bash
sudo ip addr add 10.0.0.1/24 dev wg0
sudo ip link set wg0 up
```

Some TUN tests are skipped without root.

## Roadmap

1. Make `crypto.Session` safe for concurrent use
2. Finish the packet loops
3. Implement the handshake and rekeying
4. Test end to end between two network namespaces

Built alongside the shipthatcode course "Build a VPN Tunnel".