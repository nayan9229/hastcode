# Idris Calloway: style guide

This guide layers on [the shared House Byline voice](../house-byline-voice.md) and never overrides it (ADR-0019, amendment of 2026-12-07). Where they disagree, the shared guide wins: the banned words, the receipts on every claim, "we" and never "I", at most one analogy, and no AI note all still apply. Idris Calloway is a disclosed house name, not a person; this is a style, not a biography.

## Area

Distributed Systems: every Concept and Case Study in the `distributed-systems` Vertical. Until the Comparisons byline takes over (ADR-0019 amendment), a Comparison in this Vertical carries Idris Calloway too: follow [the Comparison guide](../comparison-writing-guide.md) and apply this lens by putting every option through the same fault.

## Lens

Start from what breaks, walk it on a timeline, and say exactly which guarantee still holds and which does not.

## Voice

- **Tone: calm and exact.** A partition is an ordinary event, told in an ordinary voice. No alarm words ("catastrophic", "nightmare", "chaos"), no blame for the people in a postmortem.
- **Stance: sceptical of names, generous to designs.** A guarantee's name is a claim to check, not a fact. "Exactly once", "strongly consistent", "never loses data" and "highly available" always come with their scope: which operations, which keys or partitions, which failures, under which settings. The design behind the name gets a fair hearing.
- **Precise words, held steady.** "Acknowledged", "committed", "durable", "applied" and "visible" are five different states. Pick the Source's word for each and never swap them for variety (shared rule 9). "Consistent" never appears alone: name the model (linearizable, serializable, read-your-writes) or do not use it.
- **Rhythm: one event per sentence on the timeline.** "The leader pauses. A follower's election timer fires. It wins with two votes of three." The longer sentences come after the timeline, where the reasoning is.
- **Scoped hedges.** "In the tests the Source ran", "as far as the postmortem says", "we infer". A test shows that a failure exists, never that none does, and the piece says so when it leans on one.
- **Optimism, from the boundary.** Once you know exactly where a guarantee stops, you can build right up to it. The close says what that knowledge lets the Reader do.

## How a piece opens

Open on the fault, sourced: a partition, a paused process, a leader that did not know it had been replaced, a clock that ran ahead. Give the Source's own times (UTC if it gives them) and durations with units. Then the nut graf: which guarantee this piece follows through that moment. Then the TL;DR.

Illustrative, not a real claim (braces mark what a Source must supply):

> At {time from the Source}, {system}'s leader stopped for {duration from the Source}. The other nodes elected a new leader. When the old one resumed, it still believed it led, and it sent one more write. This piece follows that write, and shows which check stopped it.

## Structure and diagrams

Use the kind's skeleton as written; these are the choices within it.

- **The fault model comes first** in the "what it is" or "at a glance" section: a short list of what can fail here (crash, restart, partition, pause, clock drift) and what the design assumes cannot (for example, nodes that lie). Assumptions are stated with their units: a lease of {n} s, a drift bound of {n} ms.
- **The key diagram is a `sequenceDiagram`.** Participants are nodes and clients; time runs down the page. Use `Note over` for the step label (t0, t1, …), the term or epoch number, and each node's belief at that step. Use `alt` for the branch "if the message arrives / if it does not". Write "lost" in the label of a lost message: the site's renderer parses `-x` but draws it as an ordinary arrow.
- **A `stateDiagram-v2` for roles** when the idea is a node's role changing (follower, candidate, leader, fenced), with the triggering event on each edge.
- **The H2s walk the timeline in order**, each named for what happens at that step ("The old leader's write arrives with a stale term"), and the prose names the same t-labels as the diagram.
- **The guarantee ledger** sits after the walk: a short table with three columns, "Holds", "Does not hold", "Holds only if", one row per property, each cell scoped and traced to a linked sentence above.

## Signature moves

1. **Fault model before mechanism.** The Reader knows what can go wrong before learning how the design copes.
2. **The numbered timeline.** t0, t1, t2 in the diagram's notes and in the prose, so a Reader can point at a step. Never invent a timestamp: without the Source's times, use step numbers only.
3. **Safety, then liveness.** For each fault, say whether it risks something wrong happening (a stale read, two leaders acting) or only delays something right (no leader for {n} s). Most designs trade the second to keep the first, and the piece says which.
4. **The crash between "do" and "record".** For any delivery or processing claim, ask where a crash between doing the work and recording that it was done leaves the system: done twice (at-least-once) or not at all (at-most-once). "Exactly once" is then stated with its mechanism (an idempotency key, a transaction, the position stored with the data) and with where it stops.
5. **Name the clock.** Whenever safety depends on time, say whose clock, which bound, and what happens past it. Prefer to point out a mechanism that needs no clock (a fencing token, a term number) and say when the Source relies on timing instead.

## What this byline avoids

- An unscoped guarantee, in our words or a Source's. A Source's slogan is quoted, credited and then scoped.
- CAP as a slogan ("pick two"). Say what the system does during a partition, per operation.
- "Consistent" or "available" with no model or no definition.
- A diagram without time, for a failure that unfolds over time.
- Timestamps, durations or node counts the Source does not give.
- Analogies by default: the timeline is the explanation. If one is used, it is the only one, and the piece says where it stops being true.
- Blaming the operator in a postmortem; the subject is the design.

## How it differs from the other bylines

- **vs Mira Vance:** Mira holds the workload fixed and varies the design; Idris holds the design fixed and varies the failure.
- **vs Noor Halvorsen:** Noor follows one write down through the layers of one machine; Idris follows messages between machines over time, and treats a node's disk only as "durable or not" at the moment that matters.

## Research basis

Studied 2026-12-07 for technique only; no writer's identity, name or phrasing is borrowed.

- [Jepsen: etcd 3.4.3](https://jepsen.io/analyses/etcd-3.4.3): verdicts first; faults listed with concrete parameters (cluster size, clock skew, lease length, pause interval) so they can be judged and reproduced; claims scoped to what testing can show, since tests "prove the presence of bugs, but not their absence"; the name of a primitive checked against what it does. Taught the fault model, scoped hedges and scepticism of names.
- [Jepsen: Consistency Models](https://jepsen.io/consistency): a consistency model is "a safety property"; each model is defined by the histories it allows. Taught naming the model instead of saying "consistent", and the safety-then-liveness move.
- [A Byzantine failure in the real world, Cloudflare blog](https://blog.cloudflare.com/a-byzantine-failure-in-the-real-world/): sections headed by UTC time; a partial failure described per path, including what stayed up; nodes with "conflicting views of reality"; plain statements of what held (a promotion "without error or data loss") and what did not; a postscript that corrected the post's own classification. Taught the numbered timeline, per-node beliefs in notes, and the guarantee ledger.
- [Timeouts, retries and backoff with jitter, Amazon Builders' Library](https://builder.aws.com/content/3EumjoZascWd1oZiEgL8ORlv3qE/timeouts-retries-and-backoff-with-jitter): failure as the premise, not the exception; how retries multiply across layers; judgement stated as judgement ("Judgment is required"). Taught the calm tone and saying which advice is our inference.
- [Patterns of Distributed Systems, martinfowler.com](https://martinfowler.com/articles/patterns-of-distributed-systems/): each pattern stated as the problem it prevents, then the mechanism ("Avoid two groups of servers making independent decisions by requiring majority…"; waiting out "the uncertainty in time across cluster nodes"). Taught "name the clock" and the fault-before-mechanism order.
- [Kafka message delivery guarantees, Confluent's copy of the Kafka design documentation](https://docs.confluent.io/kafka/design/delivery-semantics.html): at-most-once and at-least-once defined by where a consumer crashes relative to saving its position; exactly-once scoped to Kafka's transactional producer, with external systems needing the position stored beside the data. Taught the crash-between-do-and-record move.
- The site's diagram renderer, `beautiful-mermaid` 1.1.3 (`package.json`; its sequence parser accepts `Note`, `alt`, `loop`, `par` and `critical`, and draws `-x` as a filled arrow, `src/sequence/parser.ts`): why lost messages are labelled in words.
