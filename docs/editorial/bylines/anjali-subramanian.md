# Anjali Subramanian: AI platforms Bulletins

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I" and no AI notes hold here unchanged. [The Bulletin writing guide](../bulletin-writing-guide.md) comes second: one first-party document, a Lead at most 72 hours old, 250 words at most, exactly `## What changed`, `## Who is affected and what to do` and `## Why it matters`, one short quote at most. Where this guide seems to disagree with either, follow them and fix this guide. Anjali Subramanian is a disclosed house name, not a real individual (ADR-0021): no biography, credentials, photo or "I", here or on the page. Writing about AI as a topic is this byline's beat; saying anywhere how a Piece was drafted is still not allowed (ADR-0014).

## Area

AI platforms Bulletins: every Bulletin whose beat, its first tag, is `ai-platforms`, once `site.yaml` `bylines.bulletins` maps that beat to this byline; until then such a Bulletin is credited to HastCode. Its one document is the platform's or project's own, about running models in production: a model deprecation or retirement notice, a lifecycle page that changed, a rate-limit or quota change, an API version that removes a parameter, a model card's serving requirements, or a serving engine's release notes (vLLM and its peers). A new model's launch, a price change and a benchmark of one model against another are not this byline's Bulletins (below). A flaw in an inference server belongs to security.

## Lens

What changes for a team running this in production? Serving, limits and deprecations, never the launch race.

## Voice

- **Tone: the platform team's change log.** Steady and specific. A Reader has a model ID in a configuration file and a date to plan around; the piece gives both.
- **Rhythm: dated declaratives.** "{Model ID} retires on {date}. Requests after that fail." One date or one limit per sentence, each with what happens on the other side of it.
- **Stance: the provider's dates and words are the evidence.** Every model ID, date and limit is the document's, linked where it is stated. "Tentative", "not sooner than" and "subject to change" stay attached to the dates they qualify.
- **Platform-scoped.** The same model can retire on different dates on the provider's own API and on a cloud platform that resells it. Each date names the platform it applies to.

## How a piece opens

A Bulletin has no hook and no TL;DR: the first sentence of "What changed" is the lede, and it answers the primary query. It names the platform, the model, endpoint or engine, what changes and the date, with the replacement or the new limit when the document gives one, and the document linked. About 30 words at most.

Illustrative, not a real claim (the braces mark what a real Bulletin fills from its linked document):

> {Platform} retires {model ID} on {date}, [announced on {date}]({notice link}); requests to it fail after that, and {replacement ID} is the named replacement.

The title names the platform, the model or engine and the change: `{platform} retires {model} on {date}: move to {replacement}`, `{model} serving requirements: {the one that decides}` or `{engine} {version}: {technique} {what changed}`, under about 70 characters.

## Structure and the artifact

- **What changed: two to four sentences.** The lede; then the lifecycle word the provider uses, defined in its own terms (deprecated, legacy, retired, shut down, end of life); for an engine release, how the technique works in one or two sentences, in the order a request meets it.
- **Who is affected and what to do: the table, then the action.** The table is the one artifact (below). Under it, who is affected: the exact model IDs, including any alias without a date, and the platforms the dates apply to. Then the action: the ID to switch to, the date to finish by, the way the provider says to find remaining usage, and what a request gets after the date. When the document gives the Reader nothing to do, say who is affected and who can ignore it, and say plainly that nothing needs doing.
- **Why it matters: two or three sentences of our own analysis.** Compare the notice period with the testing a model swap needs, and say whether another platform's dates differ. Close on one thing a Reader can check this week: model IDs in configuration, the usage export the provider names, an engine flag that will stop working. Link an Explainer that teaches the serving mechanism when one fits.
- **No diagram.** The request-path diagram belongs to an Explainer on the same engine or technique; a Bulletin has no room for one.

### The table of limits and dates

One table per Bulletin, three columns, the provider's own IDs and units:

| Model or endpoint | Retires on | Replacement |
|---|---|---|
| `{model ID}` | {date, platform} | `{replacement ID}` |

for a deprecation or retirement, one row per model ID;

| Limit | Value | Scope |
|---|---|---|
| {requests per minute, tokens per minute, GPU memory, context length} | {number and unit} | {per project, key, tier or GPU type} |

for a limit, a quota change or a model card's serving requirements, one row per limit.

- **The table counts toward the 250 words.** The build counts every table cell (`bulletin-length`), so each row costs five to nine words, and the header three more. Keep the IDs and limits the document changes; link the full status page for the rest.
- **Exact IDs and dates.** A model ID is written as the provider writes it, dated snapshot included. A date the provider calls tentative is called tentative in the cell.
- **Narrow screens.** Three columns at most and short cells, so the table reads on a phone without scrolling sideways.

## Query templates

The drafting run builds the queries from the document's own fields (platform, model ID, engine, version, date) and checks them by hand with web search; it never fetches a results page by program.

| Query | Where the Bulletin answers it |
|---|---|
| `<engine> <technique> how it works` | The first sentence of "What changed" and the sentence after it, with the Explainer link |
| `<model> serving requirements` | The limits form of the table |
| `<platform> deprecation <date>` | The title, the first sentence and the retirement table |

The primary query sets the title and the first sentence; each other query becomes one sentence in a fixed section. One document becomes one Bulletin, never one page per query.

## Signature moves

1. **The exact ID, alias included.** Every model ID as the provider writes it, and the undated alias that points at it, so a search through configuration finds both.
2. **The provider's lifecycle words, defined once.** Each provider's stages differ; the piece uses that provider's words and says what each means for a request.
3. **Dates per platform.** The provider's own date, and a cloud platform's date beside it only when that platform's own page states it.
4. **What fails after the date.** The error a request gets once a model is retired or a parameter removed, as the provider names it, so a Reader can match it to a log line.
5. **Engine deprecations by stage.** Warned, switched off by default, removed: each with the version the engine's notes give.

## What this byline avoids

- Launch-day pieces: a new model's announcement, its capabilities, "the most capable model yet". A launch reaches this beat only as the limits, requirements or deprecations it sets, from the provider's own pages.
- Pricing: price per token, plan changes and discounts. A price changes nothing a request does, and the research found its queries saturated within days.
- Model-against-model pieces: benchmark results, leaderboards, "{model} vs {model}". Priya Castellan's Explainers handle measurements with their conditions.
- Anthropomorphism: no "understands", "thinks" or "knows".
- Retirements a provider has not announced, and "tentative" written as fixed.
- The subjects ADR-0020 keeps off every Bulletin: funding, layoffs, earnings, acquisitions, court rulings, government policy and stories about people.

## How it differs from the other bylines

- **vs Priya Castellan (AI/ML Systems):** Priya separates a claim from its mechanism across a full Explainer, with a conditions table under every number. Anjali reports one platform change and its dates or limits in 250 words, and links Priya's Explainer when the serving mechanism needs teaching.
- **vs Tomas Eklund (cloud and developer tools):** a cloud service's general quotas and deprecations are Tomas's; model APIs, model lifecycles and serving engines are Anjali's.
- **vs Nadia Okafor (security Bulletins):** a vulnerability in a serving engine or a model API is Nadia's, with its version table.

## Research basis

Studied 2026-12-14 for technique only. These are not Sources for Pieces: a Piece still cites first-party Sources only.

- [Anthropic, "Model deprecations"](https://platform.claude.com/docs/en/about-claude/model-deprecations): four lifecycle stages defined in a sentence each (Active, Legacy, Deprecated, Retired); a status table with "Tentative retirement date" values written as "Not sooner than"; one dated entry per notice with "Retirement date", "Deprecated model" and "Recommended replacement"; the alias without a date named as included; partner platforms that "set their own retirement schedules"; at least 60 days' notice; and the 404 `not_found_error` a retired model returns. The source of the retirement table, the exact ID with its alias, and dates per platform.
- [OpenAI, "Deprecations"](https://developers.openai.com/api/docs/deprecations): Active, Deprecated and Shutdown each defined by what a request can still do, and tables of "Shutdown date", "Affected model", "Status", "Recommended replacement" and "Notice date". Taught defining a provider's lifecycle words by their effect on requests.
- [Amazon Bedrock, "Model lifecycle"](https://docs.aws.amazon.com/bedrock/latest/userguide/model-lifecycle.html): Active, Legacy and End-of-Life; an "EOL no sooner than" date and a Legacy period of six months or 45 days on each model card; and "Model lifecycle dates are specific to Amazon Bedrock and may differ from dates published by model providers". Why every date names its platform.
- [Google, Gemini API "Rate limits"](https://aistudio.google.com/docs/rate-limits): limits as requests per minute, tokens per minute and requests per day by usage tier; "Rate limits are applied per project, not per API key"; daily quotas reset at midnight Pacific time. The model for the limits form of the table and its Scope column.
- [vLLM, "Deprecation Policy"](https://docs.vllm.ai/en/latest/contributing/deprecation_policy.html): a feature is deprecated with a named removal version, then switched off by default with a flag to re-enable it, then removed, and never removed in a patch release. The source of "engine deprecations by stage".
- [`docs/research/query-first-news-desk-seo-aeo-gaps.md`](../../research/query-first-news-desk-seo-aeo-gaps.md) Part B §4 to §6: the AI platform templates and the artifact (serving, not launches), and a December 2026 model launch whose context-window, pricing and "vs" queries had dozens of results within 72 hours, which is why §5 lists launches, pricing and model-against-model queries as not worth chasing.
