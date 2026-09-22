# brzo-wacalls

Fork of [JotaDev66/WaCalls](https://github.com/JotaDev66/WaCalls) (MIT) carrying
only the VoIP layer: `voip/` (was `internal/voip`) and `wa/` (was `internal/wa`).

## Why a fork and not a dependency

Upstream keeps these packages under `internal/`, which Go forbids importing from
another module. Publishing them at the module root is the whole reason this fork
exists — the code is otherwise unmodified.

The server, HTTP API and web client are not carried: `brzo-instance` drives the
call manager directly from its own whatsmeow client.

## What it replaces

It supersedes the previous `brzo-meowcaller` transport (ADR-0027). That one never
carried inbound audio: it reached the relay with a hand-built
UDP/DTLS/SCTP/DataChannel stack, and the relay is a browser-shaped WebRTC peer.
This one dials with a real `pion/webrtc` PeerConnection and a synthetic SDP answer
describing the relay, which is what upstream does and what a packet capture of a
working call showed.

Unlike the previous fork, this one depends on **upstream `go.mau.fi/whatsmeow`**,
the same module `brzo-instance` uses — so there is no duplicate module identity
and no import rewriting to keep in sync.

## Syncing with upstream

`git remote add upstream https://github.com/JotaDev66/WaCalls.git`, then apply
upstream changes to `voip/`/`wa/` (paths shift by the `internal/` prefix). Keep
`LICENSE` and this notice intact.
