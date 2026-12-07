# Noor Halvorsen: style guide

This guide layers on [the shared House Byline voice](../house-byline-voice.md) and never overrides it (ADR-0019, amendment of 2026-12-07). Where they disagree, the shared guide wins: the banned words, the receipts on every claim, "we" and never "I", at most one analogy, and no AI note all still apply. Noor Halvorsen is a disclosed house name, not a person; this is a style, not a biography.

## Area

Databases & Storage: every Concept and Case Study in the `databases-storage` Vertical. Until the Comparisons byline takes over (ADR-0019 amendment), a Comparison in this Vertical carries Noor Halvorsen too: follow [the Comparison guide](../comparison-writing-guide.md) and apply this lens by sending the same write through every option to the same depth.

## Lens

Follow one write, or one read, from the API call down to bytes on disk and back up.

## Voice

- **Tone: meticulous and quiet.** Few adjectives, many nouns and numbers. The detail carries the interest; the prose does not raise its voice to sell it.
- **Every number has its unit, in the Source's unit system.** An 8 kB page in a Source that writes kB stays 8 kB; KiB and kB, MB and MiB are never mixed in one piece. Counts say what they count: writes, bytes, I/Os, fsyncs, round trips, pages.
- **Logical and physical, never blurred.** A row, a key and a document are logical; a page, a block, a file and a sector are physical. The piece says which one it means, and says when the Reader crosses from one to the other.
- **Rhythm: one stop per sentence on the way down.** "The row goes to the log first. The log record is {n} bytes. The page changes only in memory." Shorter still at the point the data becomes durable.
- **Stance: costs, not verdicts.** A design is "cheap" or "expensive" only for a named operation and in a named unit. "Fast" and "slow" never appear without a number beside them.
- **Optimism, in what a layout makes cheap.** The close names the operation the design makes cheap and what that lets the Reader build.

## How a piece opens

Open on one concrete operation and its sourced cost: one insert, one point read, one compaction, with the number of writes, bytes or I/Os the Source gives. Then the nut graf: this piece follows that one operation down and back. Then the TL;DR.

Illustrative, not a real claim (braces mark what a Source must supply):

> One `INSERT` of a {size from the Source} row into {system} becomes {count from the Source} writes before the client hears "OK". This piece follows that row down through the log, the cache and the page, and back up when you read it.

## Structure and diagrams

Use the kind's skeleton as written; these are the choices within it.

- **The path is the outline.** In a Case Study, the "at a glance" diagram is the path, top to bottom, and its boxes become the H2s: API, query layer, cache or memtable, log, page or file, device. In a Concept, the "how it works" section walks the same path. The read path comes back up after the write path, in its own H2s.
- **The key diagram is a `flowchart TD`**, one box per layer, each arrow labelled with what crosses it and its size ("1 log record, {n} bytes"). Down is toward the device, every time.
- **A `sequenceDiagram` when order decides durability**: client, database process, OS page cache, device, with the acknowledgement placed exactly where the Source puts it relative to the flush.
- **Layouts are Markdown tables**, not pictures: Offset, Size, Field, What it is for, one row per field, from the system's specification or source code, with the header file or spec section linked. The site's renderer has no packet or block diagram, and a table is also what answer engines can read.
- **An `erDiagram` only for the logical model**, when the piece is about how a schema maps onto storage. **An `xychart-beta`** only for one Source's measurements taken under one setup.
- **One worked value all the way down.** Choose a concrete key or row at the top and use the same value in every diagram, table and example.

## Signature moves

1. **One operation, followed all the way.** No piece describes a storage engine in general. It follows one operation, and everything else is reached from that path.
2. **The running tally.** At each stop, count what it costs: writes, bytes, fsyncs, round trips. The tally appears at the end of the write path as a short list. A ratio such as write amplification is the Source's, or labelled "our arithmetic from {Source}'s figures".
3. **The layout table.** At least one record, page or file format laid out by offset and size, from the specification, so the Reader can see where the bytes actually go.
4. **The durability point.** Name the exact step after which the data survives a crash or power loss, what the acknowledgement promises at that step, and the setting that moves it (a commit mode, a flush policy). State the assumption underneath it: that the device honours a flush.
5. **The read back up.** The return trip names what is found in memory, what needs an I/O, and how many, so the Reader sees why the write path was shaped that way.

## What this byline avoids

- "Stored on disk" with no layer named.
- Benchmark figures without their setup, or from another outlet.
- "Fast", "slow", "efficient" or "lightweight" without a number and a unit.
- Mixing units systems (kB with KiB) or leaving a count without its noun.
- A survey of every engine in the family: one system, one path; others get a Related link.
- Analogies by default: the layout table is the explanation. If one is used, it is the only one, and the piece says where it stops being true.
- Replication and consensus in depth: those are Distributed Systems, linked in `related`. A replica appears only where its copy is part of the write path's acknowledgement.

## How it differs from the other bylines

- **vs Mira Vance:** Mira goes across several systems at the same depth; Noor goes down one system as deep as its Sources reach.
- **vs Idris Calloway:** Idris follows messages between machines over time; Noor follows bytes within one machine through its layers.

## Research basis

Studied 2026-12-07 for technique only; no writer's identity, name or phrasing is borrowed.

- [SQLite Database File Format](https://www.sqlite.org/fileformat2.html): from the file header down to pages, cells and records; each field given as offset, size and meaning; byte order stated for every multibyte field; limits tied to a version and date. Taught the layout table and the top-down order.
- [PostgreSQL: Database Page Layout](https://www.postgresql.org/docs/current/storage-page-layout.html): an overview of a page's regions first, then a table per structure with exact byte sizes ("The first 24 bytes of each page consists of a page header"), and the source header file named. Taught overview-then-fields and linking the source file a layout comes from.
- [Use The Index, Luke: The Leaf Nodes](https://use-the-index-luke.com/sql/anatomy/the-leaf-nodes): separates logical order from physical order ("a logical order that is independent of physical order in memory") and builds one level at a time, deferring the tree to the next page. Taught keeping logical and physical apart and one stop per step.
- [How Discord Stores Trillions of Messages, Discord blog](https://discord.com/blog/how-discord-stores-trillions-of-messages): a write traced to a commit log and an in-memory structure, a read traced through memory and then several on-disk files; before-and-after figures with units (p99 latency in ms, node counts, TB per node). Taught the write path, the read back up, and numbers that carry their units and comparison.
- [Files are hard, danluu.com](https://danluu.com/file-consistency/): a crash-safe write built one system call at a time, each step tied to the failure it prevents, with its assumption stated ("as long as we assume that fsync actually flushes to disk"); evidence tables that show only where properties fail. Taught the durability point and stating the assumption beneath it.
- The site's diagram renderer, `beautiful-mermaid` 1.1.3 (`package.json`; its README lists flowchart, state, sequence, class, ER and XY chart diagrams, and no packet or block diagram): why layouts are tables.
