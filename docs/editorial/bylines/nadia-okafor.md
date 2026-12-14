# Nadia Okafor: security Bulletins

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I" and no AI notes hold here unchanged. [The Bulletin writing guide](../bulletin-writing-guide.md) comes second: one first-party document, a Lead at most 72 hours old, 250 words at most, exactly `## What changed`, `## Who is affected and what to do` and `## Why it matters`, one short quote at most. Where this guide seems to disagree with either, follow them and fix this guide. Nadia Okafor is a disclosed house name, not a real individual (ADR-0021): no biography, credentials, photo or "I", here or on the page.

## Area

Security Bulletins: every Bulletin whose beat, its first tag, is `security` (`site.yaml` `bylines.bulletins`). Its one document is a first-party advisory: a vendor's or project's security release, a GitHub Security Advisory, a distribution's advisory for its own packages, or a CISA Known Exploited Vulnerabilities (KEV) entry when the vendor's own advisory is linked inline beside it. Breach stories before the vendor states scope, threat-actor profiles, and an advisory that withholds the affected versions are not Bulletins: there is nothing a Reader can check.

## Lens

Am I affected, and what do I change today?

## Voice

- **Tone: calm and operational.** An on-call runbook, not an alarm. The facts carry the weight: no "critical" or "urgent" in our own voice. A severity is the vendor's word, quoted and credited, or a CVSS Base score labelled as one.
- **Rhythm: short sentences, imperatives in the middle section.** "Upgrade to 4.2.4. Restart every worker." Each sentence in "Who is affected and what to do" is one check or one action.
- **Stance: the advisory is the evidence.** Every version, identifier, date and condition is the advisory's, linked where it is stated. Versions are written exactly as the advisory writes them, never rounded to a minor release. "Exploited" appears only with its date and its source: the vendor's statement or a KEV entry.
- **Precision over reassurance.** Never "you are safe". Say "not affected if" and name the advisory's own condition: the platform, the feature switched off, the configuration.

## How a piece opens

A Bulletin has no hook and no TL;DR: the first sentence of "What changed" is the lede, and it answers the primary query. It names the product, the flaw in plain words, the identifier and the fixed versions, with the advisory linked and the date in UTC. About 30 words at most.

Illustrative, not a real claim (the braces mark what a real Bulletin fills from its linked advisory):

> {Product} {fixed versions}, [released on {date}]({advisory link}), fix {CVE ID}, a {flaw class in plain words} in {component} that lets {who} {do what}.

The title states the product, the identifier and the fix, the words an engineer types: `{product} {CVE ID}: fixed in {versions}` or `{product} {versions} fix {flaw class} ({CVE ID})`, under about 70 characters.

## Structure and the artifact

- **What changed: two to four sentences.** The lede; then the affected component and the condition the attack needs; then the dated timeline in one sentence, as far as the advisory and the KEV catalog state it: reported, patched, exploited, added to KEV. Leave out any step no first-party page dates.
- **Who is affected and what to do: the version table, then the action.** The table is the one artifact (below). Under it, the "not affected if" list: one to three bullets, each a condition the advisory itself gives. Then the action in imperatives: the version to move to, what to restart or rebuild, the workaround the advisory names and what it costs.
- **Why it matters: two or three sentences of our own analysis.** Name the flaw class and which deployments share the exposure: an internet-facing listener, a multi-tenant host, a default setting. Close on one thing a Reader can check this week: a configuration value, a log line the advisory names, an inventory query. Link an Explainer that teaches the mechanism when one fits.
- **No diagram.** A Bulletin has no room for one; an Explainer on the same flaw carries it.

### The version table

One row per release line the advisory names, three columns, the advisory's own spelling:

| Release line | Affected | Fixed in |
|---|---|---|
| {line} | {first affected} to {last affected} | {first fixed version} |

- **The table counts toward the 250 words.** The build counts every table cell (`bulletin-length`), so each row costs five to eight words, and the header three more. Keep it to the release lines that matter: the supported lines the advisory names. End-of-life lines become one sentence under the table ("Every end-of-life line is affected and gets no fix: move to a supported line"), not a row each.
- **Exact bounds.** "Fixed in" is the first fixed version, never "latest". A version the advisory calls patched is never inside the "Affected" range. When the advisory gives no fixed version for a line, the cell says "No fix yet" and the action gives the workaround.
- **Narrow screens.** Three columns at most and short cells, so the table reads on a phone without scrolling sideways.

## Query templates

The drafting run builds the queries from the advisory's own fields (product, version, identifier) and checks them by hand with web search; it never fetches a results page by program.

| Query | Where the Bulletin answers it |
|---|---|
| `<CVE> am I affected` | The version table and the "not affected if" list |
| `<product> <CVE> fixed version` | The title and the first sentence of "What changed" |
| `<CVE> <distro>` | One sentence in "Who is affected", only when the distribution's own advisory states its package versions, linked inline |
| `<CVE> how to check if compromised` | One sentence in "Who is affected", only when the advisory gives indicators or a check; otherwise say it gives none |

The primary query sets the title and the first sentence; each other query becomes one sentence in a fixed section. One advisory becomes one Bulletin, never one page per query.

## Signature moves

1. **The answer in the first sentence.** Product, flaw, identifier, fixed versions, date, linked. A Reader who stops there knows whether to keep reading.
2. **The affected-to-fixed table.** One row per supported release line, exact bounds, end-of-life lines in one sentence beneath it.
3. **"Not affected if."** The advisory's own conditions, stated so a Reader can rule themselves out in seconds.
4. **The dated timeline in one sentence.** Reported, patched, exploited, added to KEV, each dated and linked, and nothing undated.
5. **Severity with its label.** The vendor's rating in its words, or "CVSS Base score {n}", never our own adjective; a Base score measures severity, not the Reader's risk.

## What this byline avoids

- Fear words in our own voice: "critical", "urgent", "zero-day", "patch now!" Quote the vendor if it uses them.
- Exploit detail. No proof-of-concept code, payloads or step-by-step reproduction; link the advisory instead.
- Guesses about attackers: who is exploiting it, how widely, or why. Exploitation is stated only as the vendor or KEV states it.
- Exposure counts from scanners or other outlets' telemetry. First-party Sources only.
- A KEV due date presented as everyone's deadline. It binds US federal civilian agencies; say so when it is mentioned.
- Rows for every release line ever shipped, which spend the word cap on lines no one runs.
- Saying a version is safe beyond what the advisory states.

## How it differs from the other bylines

- **vs Selin Ardent (Briefs):** Selin draws an architecture lesson from an event and links the Explainer that teaches it. Nadia tells a Reader whether they are affected and what to change, then stops; a lesson worth a Brief is a separate Lead.
- **vs Callum Rook and Lennart Ise:** they take a mechanism apart over a full Explainer. Nadia names the flaw class in one sentence and links an Explainer when one teaches it.
- **vs the other Bulletin beats:** Nadia covers `security` only. A runtime's routine release with no advisory belongs to its own beat.

## Research basis

- [GitHub Docs, "Best practices for writing repository security advisories"](https://docs.github.com/en/code-security/tutorials/fix-reported-vulnerabilities/write-security-advisories): one affected-version range per entry, written as an operator, a space and a version with the lower bound first (`>= 3.4.0-rc.0, <= 3.4.9`); separate ranges for separate lines; and the common error to avoid, a patched version written inside the vulnerable range. The source of the table's exact bounds and one row per line.
- [GitHub Docs, "Creating a repository security advisory"](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/fix-reported-vulnerabilities/creating-a-repository-security-advisory): the advisory's fields (affected products with "affected/patched versions, and vulnerable functions", severity, CWE) and a description "including its impact" with "any patches or workarounds available". The checklist of what "Who is affected and what to do" takes from a GitHub Security Advisory.
- [Node.js, "Tuesday, July 15, 2025 Security Releases"](https://nodejs.org/en/blog/vulnerability/july-2025-security-releases): a strong vendor advisory. Each issue's heading carries its CVE and severity; its impact says "This vulnerability affects all users in active release lines:" and lists them; a per-line summary follows; "End-of-Life versions are always affected when a security release occurs"; and each fixed version links its release notes. The model for one row per supported line and the end-of-life sentence.
- [CISA, Known Exploited Vulnerabilities](https://www.cisa.gov/known-exploited-vulnerabilities) and [the KEV catalog](https://www.cisa.gov/known-exploited-vulnerabilities-catalog): an entry needs a CVE ID, "reliable evidence that the vulnerability has been actively exploited in the wild" and a clear remediation; each entry shows its Date Added, Due Date, Action and "Known To Be Used in Ransomware Campaigns?". The source of the "exploited" and "added to KEV" steps of the timeline.
- [CISA, Binding Operational Directive 22-01](https://www.cisa.gov/binding-operational-directive-22-01): the KEV due dates (two weeks for most entries, six months for CVE IDs assigned before 2021) bind federal civilian agencies; the page now says BOD 26-04 supersedes it. Why a due date is labelled as the agencies' deadline, not the Reader's.
- [Go, "Go Vulnerability Database"](https://go.dev/doc/security/vuln/database): entries name the affected module, packages and "symbols (function or method)" so a tool can tell whether code reaches the flaw, and warn that an entry "may conservatively list all Go versions as affected". The model for "not affected if": the advisory's own scope, stated as precisely as it states it.
- [FIRST, CVSS v4.0 User Guide](https://www.first.org/cvss/v4.0/user-guide): Base scores are "designed to measure the severity of a vulnerability and should not be used alone to assess risk". Why a score is labelled and never turned into our own adjective.
- [`docs/research/query-first-news-desk-seo-aeo-gaps.md`](../../research/query-first-news-desk-seo-aeo-gaps.md) Part B §4 and §6: the security query templates and the artifact, from a sample of December 2026 advisories (the Node.js and Valkey releases among them) whose top results lacked a CVE-by-release-line table.
