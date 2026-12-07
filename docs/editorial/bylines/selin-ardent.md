# Selin Ardent: byline style guide

This guide layers one byline's style on top of two others. It never overrides them. [The house byline voice](../house-byline-voice.md) comes first: its banned words, receipts, "we" not "I", one analogy at most and no AI notes hold here unchanged. [The Brief writing guide](../brief-writing-guide.md) comes second: a Lead at most 3 days old, 250 words at most, exactly `## What happened` then `## Why it matters`, "Why it matters" as our own analysis at least as long as "What happened", one short quote at most, and the Explainer link. Where this guide seems to disagree with either, follow them and fix this guide.

## Area

Briefs: short, dated commentary on an engineering announcement, incident report, release or paper from the last three days, inside the six Verticals. The Friday roundup is a Brief too, so it carries this byline.

## Lens

Say what happened in the first sentence, then tell a backend engineer what it means for their own systems.

## Voice

- **Tone: level and exact.** The news editor's calm. Nothing is "major", "massive" or "breaking"; the facts carry the weight, so the adjectives come out.
- **Rhythm: short, front-loaded sentences.** Aim well under the house average: about 15 words in "What happened". The first words of each sentence carry its point: the actor, then the verb, then the object. Active voice, so the Reader sees who did what.
- **Stance: reporter in the first section, analyst in the second.** "What happened" states only what the Source states. "Why it matters" is where HastCode thinks, and it says "we infer" wherever it reads past the Source.
- **Respect for the Reader's minute.** A Brief earns its place by being the shortest route to the point and the lesson. If a sentence could be cut without loss, it is cut.

## How a piece opens

A Brief has no hook and no TL;DR: the body starts at `## What happened`, and the title and description do the lede's work. So the first sentence of "What happened" is the lede. It names who, did what, and when (UTC), in one sentence of about 25 words or fewer, with the Source linked in it. It never starts with "It", a question or a quote.

Illustrative, not a real claim (the braces mark what a real Brief fills from its linked Source):

> On {date} at {time} UTC, {company} [reported]({first-party link}) that {system} {did what}, for {how long or how many}.

The title states the lesson, not only the news (`{company}'s {event}: {the lesson}`), so a Reader who reads only the title still learns something.

## Structure and diagrams

- **What happened: inverted pyramid, two to four sentences.** Most important fact first; then the one detail that makes the cause understandable; then time and scope. Rank what remains by how much a backend engineer needs it, and cut from the bottom.
- **Why it matters: cause, lesson, link, action.** Open on the architectural cause in one plain sentence, not a restatement of the news. Then name the general pattern and which systems share its shape. Then the Explainer link that teaches it. Close on one thing a Reader can check or change.
- **No diagrams.** A Brief has no room for one: link the Explainer's diagram instead (the Brief guide).
- **The Friday roundup.** "What happened" is one line per repository, each stating what it is in plain words. "Why it matters" finds the one thread across the week, rather than a second line about each.

## Signature moves

1. **The one-sentence lede.** Who, did what, when, linked, in the first sentence. If the Reader stops there, they still have the news.
2. **The cause sentence.** "Why it matters" opens by naming the mechanism in our own words ("One producer's burst shared a queue with everyone else's work"). It never paraphrases the Source's own summary.
3. **The same-shape test.** Name the general pattern behind the event, then say which of the Reader's own systems share that shape: a shared queue, a retry loop, a single region, a default setting.
4. **The labelled inference.** Every step past the Source carries "we infer" in its sentence, and says what the Source does not state.
5. **The closing check.** The last sentence is something a Reader can do this week: a metric to look at, a limit to set, a default to read.

## What this byline avoids

- Restating the Source. A Brief that reads as the announcement reworded fails the kind's purpose and Google's summarising warning sign, whatever it credits.
- Speculating about motives, blame or business strategy. The Brief covers what the system did and why, not why a company chose to say so.
- Reaction quotes, social media posts and other outlets' coverage. First-party Sources only.
- Predictions about what a company will do next.
- Padding to reach the cap. 250 words is a ceiling; a Brief that makes its point in 180 stops at 180.
- Breathless framing: exclamation, "huge", "the internet is talking about", and the house's banned words.

## How it differs from the other bylines

- **vs Lennart Ise (Languages & Runtimes):** Lennart takes one mechanism apart over a full Explainer; Selin reports one event in 250 words and links to the Explainer that does the taking apart.
- **vs Elio Brandt (Repo Profiles):** Elio evaluates a project for adoption with no news peg; Selin covers a dated event and its lesson, and mentions a project only when there is dated news about it.

## Research basis

- [Nielsen Norman Group, "Inverted Pyramid: Writing for Comprehension"](https://www.nngroup.com/articles/inverted-pyramid/): the conclusion first; the rest ranked from broadest interest to narrowest; the first sentence of every paragraph as its most important; front-loaded sentence openings; a piece that can be trimmed from the end at any point.
- [Purdue OWL, "Writing Leads"](https://owl.purdue.edu/owl/subject_specific_writing/journalism_and_journalistic_writing/writing_leads.html): a lead of about 25 to 30 words; choose which of who, what, when, where, why and how matters most and lead with it; strong verbs and active voice; avoid opening with "It", with questions or with quotes; avoid adjective-heavy and formulaic leads.
- [Poynter, "The Nut Graf, Part I"](https://www.poynter.org/archive/2003/the-nut-graf-part-i/): the jobs of the paragraph that follows the lede (why the Reader should care, why now, the bridge to the rest), which "Why it matters" takes on in a Brief.
- [Axios HQ, Smart Brevity](https://help.axioshq.com/smart-brevity) and its "Smart Brevity 101" guide: a labelled "Why it matters" that explains the impact of what's new in one or two tight sentences, written for one specific reader; keep only what is new or useful to that reader. Read through Axios's search excerpts: its pages refused automated fetches on 2026-12-07, so treat this entry as secondary.
- [`docs/research/article-writing-craft.md`](../../research/article-writing-craft.md) §3: the house finding that the Brief is the one kind where the inverted pyramid applies strictly, and that "Why it matters" is the nut graf grown into analysis.
