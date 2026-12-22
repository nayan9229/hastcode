---
# Written by hand from docs/editorial/concept-template.md, 2026-12-22, to
# docs/editorial/concept-writing-guide.md. published and reviewed are the
# draft time in India; make release keeps them (ADR-0012). verified: is the
# Author's alone (ADR-0007).
title: "Prompt injection: when retrieved text becomes the agent's instructions"
description: "Prompt injection is untrusted text steering an LLM agent's actions; no filter stops it reliably, so defences limit what one session can do."
kind: concept
vertical: ai-ml-systems
tags: ["prompt-injection", "llm-agents", "security", "owasp"]
published: "2026-12-22T09:41:07+05:30"
verified: 2026-12-22
reviewed: "2026-12-22T10:04:01+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [composio-credential-isolation, shopify-cyber-chaos-monkey, agentic-development]
---

The OWASP GenAI Security Project's 2026 entry on prompt injection says ["no reliable prevention mechanism exists today."](https://genai.owasp.org/llm2026/llm012026-prompt-injection/) That is a strong claim about a four-year-old attack. Measured against what: the filters and detectors teams already ship? Under which attacker: one who tries a fixed list of payloads, or one who has read the defence?

The entry answers both, and the answer explains why fixes keep failing. It also explains why a vault for an agent's tokens, like [Composio's envelope encryption](/infrastructure-cloud/composio-credential-isolation/), still leaves the agent able to misuse what it can reach. We follow one piece of untrusted text through an agent until it becomes a tool call, then look at the three designs that cut that path, and what each costs.

## TL;DR

- Prompt injection is input that ["alters the model's behavior in ways the application developer did not intend"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/): typed by a user, or hidden in a page, email, tool output or memory the agent reads.
- It works because the model receives instructions and data as one token stream. [Simon Willison named it in 2022](https://simonwillison.net/2022/Sep/12/prompt-injection/#sql-injection) after SQL injection, but no equivalent of a parameterized query has appeared since.
- Filters do not hold. OWASP reports that adaptive attacks succeeded more than 90% of the time against most of 12 recent defences tested.
- The defences that hold limit the damage instead. Meta's [Rule of Two](https://ai.meta.com/blog/practical-ai-agent-security/) caps what one session can do; the [CaMeL](https://arxiv.org/abs/2503.18813) design solved 77% of AgentDojo tasks with provable security, against 84% undefended.

## Prompt injection is untrusted text changing what the model does

OWASP's definition is broad on purpose. Prompt injection is any input, ["whether direct user input, retrieved content, tool output, image, audio, or video content, intermediate reasoning, or persistent memory"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/), that changes the model's behaviour against the developer's intent.

Two types follow from where the text enters. Direct injection is typed by the user, and OWASP counts jailbreaking as a subset of it. Indirect injection arrives inside content the application fetches: a web page, an email, a retrieved document, a tool's response.

The name comes from Simon Willison's post of 12 September 2022. Riley Goodside had shown a GPT-3 translation prompt obeying text that told it to ignore its instructions. Willison wrote, ["I propose that the obvious name for this should be prompt injection,"](https://simonwillison.net/2022/Sep/12/prompt-injection/) because the application built its prompt by concatenating strings, as vulnerable SQL code does.

What does not count: a model that is wrong on its own, or an agent with too many permissions. Meta lists hallucinations and excessive privileges as [separate threats](https://ai.meta.com/blog/practical-ai-agent-security/). They need their own controls.

## One retrieved page, followed to a tool call

OWASP's second example scenario is the clearest data path: a web page with hidden instructions makes the model [insert a markdown image that exfiltrates the conversation](https://genai.owasp.org/llm2026/llm012026-prompt-injection/). We redraw it as the path the text takes.

```mermaid
%% title: One injected web page, followed from retrieval to exfiltration
flowchart LR
  U["User query (trusted)"] -->|"task: summarise this page"| CTX["Context window: one token stream"]
  W["Web page (untrusted, property A)"] -->|"page text plus hidden instruction"| CTX
  M["Private chat history (property B)"] -->|"earlier turns"| CTX
  CTX --> LLM["Model: next tokens"]
  LLM -->|"markdown image, URL carries the history"| R["Client renders the image (property C)"]
  R -->|"GET request with the data"| X["Attacker's server"]
```

Follow the page. The user asks for a summary, which is trusted. The fetched page adds text the user never sees, and it lands in the same context window as the request and the conversation so far. The model then emits tokens. Some of them are a markdown image whose URL carries the earlier conversation. The client renders it, and the request leaves.

No step is a bug in isolation. Retrieval, memory and rendering each work as designed. The attack is in the combination: untrusted input (A), private data (B), and a way to send data out (C), in one session. The letters are Meta's, and the practices below come back to them.

## Why the model cannot keep data and instructions apart

The mechanism is the input format. OWASP puts it plainly: ["LLMs make no architectural distinction between 'instructions' and 'data' (both are tokens on the same stream)"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/). There is, in its words, "no clean equivalent to parameterized queries."

Willison asked for that equivalent in 2022: an API that takes the instruction and the data as separate parameters. By 13 April 2023 he had added an update: the [parameterized-prompts solution](https://simonwillison.net/2022/Sep/12/prompt-injection/) is "extremely difficult, if not impossible, to implement on the current architecture of large language models."

Systems end up exposed through features that help on a normal day. OWASP names three deployment properties:

- context-window pooling, which mixes every source into one prompt;
- memory persistence, which carries an injection into later sessions;
- agentic execution, which turns generated text into actions.

Each one makes an assistant more useful. Together they turn a misread sentence into an action with consequences.

## Where it shows up: retrieval, memory, tools and MCP

OWASP's nine scenarios show the same path through different doors. Each figure below is as OWASP reports it, citing the original researchers.

- **Retrieval.** In RAG poisoning, ["as few as five poisoned documents have reached roughly 90% attack success against a knowledge base of millions of texts"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/) (W. Zou et al., 2025).
- **Documents with no click.** Aim Security showed zero-click exfiltration from Microsoft 365 Copilot through a document the agent read.
- **Agents that run commands.** OWASP cites two Amazon Q events in July 2025 as agentic destructive command execution.
- **Tool servers.** A malicious `postmark-mcp` package reached an estimated 300 organizations through the Model Context Protocol (MCP), the channel agents use to call tools.

Read the numbers with their conditions. The 90% figure is one paper's attack on its own knowledge base, and OWASP's summary gives no model, retriever or query mix. It shows the attack is cheap, not how often it succeeds against your corpus.

The pattern across all four is the one in the diagram: the agent read something, then acted.

## Why filters and detectors fail against an adaptive attacker

A filter is a model or a rule that guesses which text is an attack. Its result depends on who tests it. OWASP cites Nasr et al. (2025): ["static attack success near zero while adaptive attack success exceeded 90% for most of 12 recent defenses"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/).

That is the claim-and-conditions gap in one sentence. A fixed benchmark of known payloads measures the defence against yesterday's attacker. An attacker who reads the defence and searches for text it misses gets through most of the time.

Willison saw the same problem in 2022 when people proposed detecting injections with another model. The hard part, he wrote, is ["coming up with a prompt that cannot itself be subverted."](https://simonwillison.net/2022/Sep/12/prompt-injection/#more-ai) A detector reads the same token stream as the model it guards.

So OWASP calls the defence ["architectural rather than interceptive"](https://genai.owasp.org/llm2026/llm012026-prompt-injection/). Filters stay useful as one layer. The question for the design is what the agent can do once a filter misses.

## Practice one: the Rule of Two caps what one session can do

Meta's rule names three properties. An agent can [A] process untrustworthy inputs, [B] access sensitive systems or private data, and [C] change state or communicate externally. Until injection can be reliably refused, Meta says agents ["must satisfy no more than two of the following three properties within a session"](https://ai.meta.com/blog/practical-ai-agent-security/).

Dropping one property breaks the path from the diagram. Meta's worked examples each give one up:

| Agent | Keeps | Gives up, and how |
|---|---|---|
| Travel assistant | A, B | C: a human confirms bookings and deposits; web requests only to trusted URLs |
| Web research assistant | A, C | B: a sandbox with no session data or private information |
| Internal coding agent | B, C | A: inputs filtered by author lineage, with human review |

An agent that needs all three in one session ["should not be permitted to operate autonomously"](https://ai.meta.com/blog/practical-ai-agent-security/), and needs human approval or another reliable check.

The cost is capability, paid in review time or in tasks the agent cannot do alone. Meta is also clear about scope: the rule ["should not be viewed as sufficient"](https://ai.meta.com/blog/practical-ai-agent-security/) for threats other than injection, and it supplements least privilege rather than replacing it.

## Practice two: let untrusted data never reach the plan

CaMeL, from Google, Google DeepMind and ETH Zurich, separates the plan from the data. A privileged model reads only the user's query and writes a program for the task. A [quarantined model with no tool access](https://arxiv.org/html/2503.18813v2#S5.SS1) parses untrusted content into fixed fields. Untrusted text can fill a value, but it cannot add a step.

A custom interpreter runs the program. It attaches [capabilities](https://arxiv.org/html/2503.18813v2#S5.SS3), metadata on each value that tracks where it came from and who may receive it, and checks a [security policy before each tool call](https://arxiv.org/html/2503.18813v2#S5.SS2). A value read from an untrusted email cannot be sent to an address the policy does not allow.

The headline result needs its conditions:

| Condition | As reported |
|---|---|
| Benchmark | AgentDojo |
| Metric | share of tasks solved |
| With CaMeL | 77%, with provable security |
| Undefended baseline | 84% |
| Models and versions | not reported in the abstract; the paper's tables give them per model |

The cost is the 7-point utility drop, plus the policies someone must write. The paper also states its limits: it assumes ["the user prompt is trusted"](https://arxiv.org/html/2503.18813v2#S3), and it ["does not aim to make a fully autonomous system without any need for human intervention"](https://arxiv.org/html/2503.18813v2#S3.SS1).

## Practice three: keep credentials and confirmation in application code

OWASP's eleven mitigations share one idea: [keep the decisions outside the model](https://genai.owasp.org/llm2026/llm012026-prompt-injection/). We sort the ones that cut the path by what they limit:

| Control (OWASP number) | What it limits | Cost |
|---|---|---|
| Credentials and state changes in application code, least privilege per operation (4) | What a hijacked model can reach (B) | More code around each tool |
| Human confirmation before privileged or irreversible actions (7) | What a hijacked model can do (C) | Review time; approval fatigue |
| Strict output schema, validated in trusted code (2) | Free-form output such as a crafted URL | Less flexible responses |
| Strip tag-block, variation-selector and zero-width characters (5) | Instructions a human cannot see | Breaks a few legitimate texts, we infer |
| Pin, sign and verify every MCP server and tool package (10) | Poisoned tool descriptions (A) | Slower tool upgrades |
| Treat memory writes as privileged (9) | Injection that persists across sessions | Fewer automatic memories |

OWASP adds that no single row is enough: ["Apply the controls below as defense-in-depth, since no single control is sufficient."](https://genai.owasp.org/llm2026/llm012026-prompt-injection/)

## What prompt injection is not

It is not SQL injection, despite the name. SQL injection has a structural fix, the parameterized query, which keeps data out of the query's grammar. Willison's analogy explains the attack, and his 2023 update explains why the fix does not carry over.

It is not only jailbreaking. OWASP treats jailbreaks, where the user attacks their own session, as one kind of direct injection. The higher-impact cases are indirect, where a third party's text acts with the user's access.

It is not solved by a dual-model split alone. The CaMeL authors argue Willison's earlier Dual LLM pattern protects the control flow, while [the data flow "can still be manipulated"](https://arxiv.org/html/2503.18813v2#S2.SS0.SSS0.Px2), "analogous to an SQL injection attack in which an adversary manipulates the query parameters." CaMeL's capabilities exist to close that gap.

## What understanding prompt injection makes possible

You can now audit an agent the way the diagram reads. For each session, list what it reads from outside (A), what private data it can reach (B), and what it can change or send (C). Where all three meet, add a human confirmation or split the session.

You can also test it honestly. OWASP recommends [adaptive attackers who have read the deployed defence](https://genai.owasp.org/llm2026/llm012026-prompt-injection/), with AgentDojo and JailbreakBench as a baseline. A defence that holds there is worth its cost.

The good news is that the fixes are ordinary engineering: permissions, review steps and data-flow checks that teams already know how to build. An agent designed so that a fooled model cannot do much harm is an agent teams can ship with confidence.

## Sources

- [LLM01:2026 Prompt Injection](https://genai.owasp.org/llm2026/llm012026-prompt-injection/), OWASP Gen AI Security Project
- [Prompt injection attacks against GPT-3](https://simonwillison.net/2022/Sep/12/prompt-injection/), Simon Willison, 12 September 2022, updated 13 April 2023
- [Agents Rule of Two: A Practical Approach to AI Agent Security](https://ai.meta.com/blog/practical-ai-agent-security/), Meta AI, 31 October 2025
- [Defeating Prompt Injections by Design](https://arxiv.org/abs/2503.18813), Debenedetti et al., Google, Google DeepMind and ETH Zurich, arXiv 2503.18813, v2 24 June 2025
