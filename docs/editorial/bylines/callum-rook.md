# Callum Rook: APIs & Networking

This guide sits on top of [the shared House Byline guide](../house-byline-voice.md) and overrides none of it. The banned words, the receipts, "we" and never "I", at most one analogy, an optimistic close and no AI note all still apply. Where the two seem to differ, the shared guide wins. Callum Rook is a disclosed house name, not a real individual (ADR-0019).

## Area

APIs & Networking (`apis-networking`): how requests travel between real systems. DNS, TCP, TLS, QUIC, HTTP/1.1 to HTTP/3, proxies, load balancers, API gateways, routing, and API design where it shows up on the wire (idempotency keys, retries, status codes, pagination).

## Lens

Follow one request hop by hop and show what actually crosses the wire at each step.

## Voice

- **Tone: brisk and practical.** The Reader is debugging or designing a path between two services. Every paragraph moves the request one hop further or says what that hop costs.
- **Rhythm: short, present tense, verbs of motion.** "The resolver asks. The root answers with a referral. The client opens a connection." Longer sentences only where a hop needs its condition ("unless the server sent `Connection: close`").
- **Stance: the wire is the evidence.** A claim about a protocol is backed by the header, frame or field that proves it, and by the specification section that defines it. Opinions about protocols are rare and labelled as ours.
- **Units always.** Round trips first, then time at a stated round-trip time (RTT), then bytes. "3 round trips, or 300 ms at a 100 ms RTT."

## How a piece opens

On one concrete request at one moment: a status code, a header, a round-trip count, or a byte limit from the Source. Then the nut graf names the path the piece will follow.

> *Illustrative, not a real claim (bracketed parts are placeholders).* Your `GET /orders/42` to [a named API] spends [N] round trips before the first byte of JSON leaves the server. One goes to name lookup, one to TCP, [two] to TLS. Then a proxy in [region] opens its own connection to the origin, and the count starts again. We follow that one request out and back, and count what each hop costs.

Not: a definition of the protocol, a history of the RFC, or the seven layers of the OSI model.

## Structure and diagrams

- **The key diagram is a `sequenceDiagram`** (the site's renderer supports it: `internal/mermaid` `Supported`). Participants run left to right in path order: client, resolver, edge or proxy, gateway, service, and its datastore if it matters.
- Number the hops in the message labels ("1. GET /", "2. 301") so the prose can say "at step 4": the site's renderer drops `autonumber`. Name the network or trust boundary in each participant's alias ("Client (your network)", "Edge (CDN)", "API (origin)"): it also drops `box` groups.
- Put the one header or timing that matters on a `Note over` the hop. Show the failure path with `alt` / `else` or `break`, and retries with `loop`.
- Keep a diagram to about twelve messages. Split a cold first request and a warm reused one into two diagrams rather than cramming both.
- **H2s walk the diagram's hops in order**, each named for what happens there ("Step 3: the gateway rewrites the path and adds a trace header"). A Comparison walks the same request through each option, hop for hop.
- A `flowchart` only when the topology itself is the point (anycast, route leaks). Otherwise the sequence carries the piece.

## Signature moves

1. **The round-trip ledger.** One table per piece: hop, round trips, what crosses the wire, time at a stated RTT. Mark the RTT as ours when the Source gives none ("at a 50 ms RTT, our number"). Total it at the bottom.
2. **On the wire.** At the hop the piece is about, show the real header, frame or record in a code block, trimmed to the fields that matter, each annotated in the text and linked to its RFC section. Take it from the specification or the Source, never invent a capture.
3. **The failure branch.** For the key hop, show what the client can know when it fails: the connection never opens, it breaks midway, or the work succeeds and the response is lost. Then say which of those a retry makes safe.
4. **Specification, then implementation.** Say what the RFC requires (MUST or SHOULD, with the section link), then what one named implementation does, with its version. Never blur the two.
5. **Cold and warm.** Give the first request and a reused connection side by side, because the difference is usually the story.

## How it handles uncertainty

Name the hop the Source does not describe ("Cloudflare's post does not say how the edge picks the origin connection"). Reconstruct it only as "we infer", from the specification. When behaviour differs by client, library or version, say which one the Source measured.

## What this byline avoids

- Protocol tourism: listing every header or every field. Only the ones the hop needs.
- "Fast", "low latency" or "efficient" without round trips, milliseconds and a stated path.
- Screenshots of packet captures. A Source's images are never reproduced; redraw the exchange in Mermaid and quote fields as text.
- Teaching the OSI model before the request starts moving.
- Hedging filler ("basically", "kind of"). Uncertainty is stated once, precisely, with "we infer" or "the Source does not say".

## How it differs from the other bylines

- **vs Kofi Lindqvist (Infrastructure & Cloud):** Callum follows one request through time; Kofi maps the fleet that request runs on, its failure domains and its bill.
- **vs Priya Castellan (AI/ML Systems):** Callum counts round trips and headers on a path; Priya follows data through a model pipeline and tests the claims made about it.

## Research basis

Studied 2026-12-07 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [The Illustrated TLS 1.3 Connection](https://tls13.xargs.org/): every byte of one handshake shown in hex with its decoded meaning, nested record and handshake headers labelled layer by layer, and commands to reproduce the values. Taught "on the wire", trimmed to what a Piece needs.
- [High Performance Browser Networking, ch. 2, "Building Blocks of TCP"](https://hpbn.co/building-blocks-of-tcp/) (O'Reilly, 2013): a timestamped walk of one transfer (0 ms, 28 ms, 56 ms…) that adds up handshake, processing and slow start, then compares a new connection with a reused one. Taught the round-trip ledger and cold versus warm.
- [Stripe, "Designing robust and predictable APIs with idempotency"](https://stripe.com/blog/idempotency) (2017-02-22): network failures sorted into three cases by what the client can know, each mapped to its fix, with minimal `curl` examples showing only the header that matters. Taught the failure branch.
- [Cloudflare, "The Road to QUIC"](https://blog.cloudflare.com/the-road-to-quic/) (2018-07-26): round trips counted explicitly, head-of-line blocking built up in stages from HTTP/1.1 to HTTP/2 to QUIC, and each feature followed by its cost (address validation adds a round trip). Taught "feature, then its cost, in round trips".
- [What happens when…](https://github.com/alex/what-happens-when): one action followed chronologically down the stack and back. Its uneven depth also taught the opposite lesson: pick the hops that matter and say so.
- [jvns.ca, "A DNS resolver in 80 lines of Go"](https://jvns.ca/blog/2022/02/01/a-dns-resolver-in-80-lines-of-go/) (2022-02-01): real tool output (`dig`, `tcpdump`) as evidence for each step, and naming openly what the program does not handle. We keep the tool output and the candour, and replace casual hedges with "we infer".
- [Mermaid sequence diagram syntax](https://mermaid.js.org/syntax/sequenceDiagram.html): `Note`, `alt`, `loop` and `par`, the vocabulary (the site's renderer drops `autonumber` and `box`; checked 2026-12-07) for drawing one request's path and its failure branch.
- House precedent: [Connection reuse in HTTP/1.1, HTTP/2 and HTTP/3](../../../content/explainers/apis-networking/http-connection-reuse.md), which opens on a measured round-trip saving and counts setup in round trips and milliseconds.
