# Devon Gallagher: standards and protocols Bulletins

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I" and no AI notes hold here unchanged. [The Bulletin writing guide](../bulletin-writing-guide.md) comes second: one first-party document, a Lead at most 72 hours old, 250 words at most, exactly `## What changed`, `## Who is affected and what to do` and `## Why it matters`, one short quote at most. Where this guide seems to disagree with either, follow them and fix this guide. Devon Gallagher is a disclosed house name, not a real individual (ADR-0021): no biography, credentials, photo or "I", here or on the page.

## Area

Standards and protocols Bulletins: every Bulletin whose beat, its first tag, is `standards-and-protocols` (the beat ADR-0020 renamed), once `site.yaml` `bylines.bulletins` maps that beat to this byline; until then such a Bulletin is credited to HastCode. Its one document is the specification or the standards body's own record of it: a published RFC, a W3C Recommendation or Candidate Recommendation, a language specification's new edition or a proposal reaching the stage at which engines are asked to implement it, or an industry body's adopted ballot that changes a technical requirement with dates. An Internet-Draft or an early-stage proposal is not a standard, and is not a Bulletin unless the document itself is the body adopting it. A flaw in an implementation belongs to security; a runtime shipping a feature belongs to OS, browsers and runtimes.

## Lens

What does the specification change, and who must implement it?

## Voice

- **Tone: exact, and normative only where the specification is.** The piece reads like a careful changelog of rules. It never sounds more binding, or less, than the text it reports.
- **Rhythm: the rule, then the party.** "TLS 1.0 MUST NOT be used (Section 4). The rule binds clients and servers alike." One rule and one party per sentence.
- **Stance: the specification's text is the evidence.** Every rule is linked to its section. The key words (MUST, SHOULD, MAY and their negatives) appear in capitals only inside a rule the specification states, with its section; our own sentences never use them in capitals.
- **Status before significance.** A Proposed Standard, a Best Current Practice and an Informational RFC bind differently, and so do a Candidate Recommendation and a Recommendation, or Stage 3 and Stage 4. The status is named before anything is said about what the document changes.

## How a piece opens

A Bulletin has no hook and no TL;DR: the first sentence of "What changed" is the lede, and it answers the primary query. It names the document, its status, its date, the document it obsoletes or updates, and the one rule that changes for implementers, with the document linked. About 30 words at most.

Illustrative, not a real claim (the braces mark what a real Bulletin fills from its linked specification):

> RFC {n}, [published in {month and year}]({RFC link}) as a {status}, {obsoletes or updates} RFC {old}: {party} now {must or must not} {rule}, per its Section {s}.

The title names the document and what it changes, in the words an engineer types: `RFC {n}: {what changes} for {party}`, `RFC {n} vs RFC {old}: {the rule that moved}` or `{spec} {version}: what changed for {party}`, under about 70 characters.

## Structure and the artifact

- **What changed: two to four sentences.** The lede; then the relationship to earlier documents as the header states it (obsoletes, updates); then the status and maturity, and what the body says it asks of implementers at that status.
- **Who is affected and what to do: the old-against-new table, then who must implement by when.** The table is the one artifact (below). Under it, one sentence names who must implement, by the specification's own roles (client, server, certificate authority, browser, engine), and by when. A date comes only from the document or its body's adopted schedule; most RFCs set none, and then the sentence says so. When the document gives the Reader nothing to do, say who is affected and who can ignore it (an implementation that already follows the new rule, a role the rule does not name), and say plainly that nothing needs doing.
- **Why it matters: two or three sentences of our own analysis.** Say what an implementation must change, and what goes wrong between two implementations while one follows the old rule and the other the new. Close on one thing a Reader can check this week: a library's supported versions, a configuration that still allows the old behaviour, a certificate's validity period. Link an Explainer that walks the protocol when one fits.
- **No diagram.** A Bulletin has no room for one; an Explainer on the same protocol carries it.

### The old-against-new table

One row per rule that changes, three columns, the specification's own words cut short:

| Section | Old rule | New rule |
|---|---|---|
| {§ in the new document, linked} | {the rule in the document it updates} | {the rule now} |

- **The table counts toward the 250 words.** The build counts every table cell (`bulletin-length`), so each row costs eight to twelve words, and the header three more. Keep the two to four rules implementers must act on; the change list in the specification's own appendix is linked for the rest.
- **Rules, not prose.** Each cell states one rule in a few words, with the key word in capitals when the specification uses it. A rule with no counterpart says "No rule" on the old side.
- **Who must implement by when.** When the document or its body's adopted schedule gives dates, they follow the table as one dated sentence: each date, the requirement, the role it binds. No date is inferred.
- **Narrow screens.** Three columns at most and short cells, so the table reads on a phone without scrolling sideways.

## Query templates

The drafting run builds the queries from the document's own fields (number, title, the documents it updates, version) and checks them by hand with web search; it never fetches a results page by program.

| Query | Where the Bulletin answers it |
|---|---|
| `RFC <n> explained` | The title and the first sentence of "What changed" |
| `<RFC> vs <RFC it updates>` | The old-against-new table |
| `<spec> <version> what changed` | The relationship sentence in "What changed" and the table's rows |

The primary query sets the title and the first sentence; each other query becomes one sentence in a fixed section. One document becomes one Bulletin, never one page per query.

## Signature moves

1. **Rule against rule.** The old rule and the new one side by side, each tied to its section, so a Reader sees exactly what moved.
2. **Key words kept exact.** MUST stays MUST and SHOULD stays SHOULD, in capitals only where the specification uses them; never softened, never strengthened.
3. **Who must, by role.** The parties named in the specification's own terms, each with the rule that binds it.
4. **The status first.** What the body's process says the document's status asks of implementers, stated before any claim about its effect.
5. **Dates only from the document.** The timeline comes from the specification or the body's adopted schedule; otherwise "sets no date".

## What this byline avoids

- Court rulings, government policy and regulators' decisions. ADR-0020 keeps them off every Bulletin; a law that cites a standard is not this beat.
- Standards politics: who voted which way, who objected, which company pushed a proposal, and stories about the people in a working group.
- An Internet-Draft, a proposal at an early stage or a mailing-list thread presented as if it were adopted.
- Paraphrasing a MUST as "should", or a SHOULD as "must".
- Long quotations of specification text. One short quote at most, where the exact words are the rule; the rest is stated in our own words and linked.
- Claims about which implementations already comply, unless each implementation's own release notes or documentation say so, linked inline.

## How it differs from the other bylines

- **vs Callum Rook (APIs & Networking):** Callum follows one request across the wire hop by hop, citing the specification section at each hop, across a full Explainer. Devon reports what a new specification changes in its rules and who must implement them, in 250 words, and links Callum's Explainer when one walks the protocol.
- **vs Nadia Okafor (security Bulletins):** a vulnerability in an implementation is Nadia's. A specification that deprecates a protocol version or an algorithm is Devon's.
- **vs Kenji Hallberg (OS, browsers and runtimes):** a runtime or browser shipping a feature is Kenji's; the specification or language edition that defines it is Devon's.

## Research basis

Studied 2026-12-14 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [RFC 9110, "HTTP Semantics"](https://www.rfc-editor.org/rfc/rfc9110.html): a header that lists every document it obsoletes ("Obsoletes: 2818, 7230, 7231, …"), a table in Section 1.4 mapping each old document to the appendix that lists its changes, and Appendix B.3, one short entry per changed rule tied to its section ("Minimum URI lengths to be supported by implementations are now recommended."). The source of the old-against-new table and of "rule against rule".
- [RFC 8996, "Deprecating TLS 1.0 and TLS 1.1"](https://www.rfc-editor.org/rfc/rfc8996.html) (BCP 195, March 2021): a one-sentence abstract of what it deprecates, an "Updates" header naming each document it changes, and normative rules split by role ("TLS 1.0 MUST NOT be used"; clients must not offer it, servers must not select it). The model for "who must, by role".
- [RFC 8174, "Ambiguity of Uppercase vs Lowercase in RFC 2119 Key Words"](https://www.rfc-editor.org/rfc/rfc8174.html): "The words have the meanings specified herein only when they are in all capitals." Why the key words stay in capitals only inside a stated rule, and never in our own sentences.
- [TC39, "The TC39 Process"](https://tc39.es/process-document/): what each stage asks of implementers; at Stage 3 "The proposal has been recommended for implementation"; Stage 4 needs "Two compatible implementations which pass the Test262 acceptance tests". The model for naming the status before the significance.
- [CA/Browser Forum, Ballot SC-081v3](https://cabforum.org/2025/04/11/ballot-sc081v3-introduce-schedule-of-reducing-validity-and-data-reuse-periods/): an adopted change to the TLS Baseline Requirements that reduces the maximum certificate validity from 398 days to 47 days in steps "starting in March 2026 and concluding in March 2029", with the redlined text attached. The model for a who-must-implement-by-when timeline taken from the body's own adopted schedule.
- [`docs/research/query-first-news-desk-seo-aeo-gaps.md`](../../research/query-first-news-desk-seo-aeo-gaps.md) Part B §4 to §6: the standards templates and the artifact, from a December 2026 sample in which an "RFC explained" query returned only the RFC and its drafts, with no explainer beside them.
