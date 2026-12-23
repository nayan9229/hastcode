---
# Written by hand from docs/editorial/concept-template.md, 2026-12-23, to
# docs/editorial/concept-writing-guide.md. published and reviewed are the
# draft time in India; make release keeps them (ADR-0012). verified: is the
# Author's alone (ADR-0007).
title: "Agent memory: how an LLM agent keeps state between sessions"
description: "Agent memory is state an LLM agent writes in one session and reads in the next; we follow one fact through that loop and where it fails."
kind: concept
vertical: ai-ml-systems
tags: ["agent-memory", "llm-agents", "context-window", "security"]
published: "2026-12-23T11:20:04+05:30"
verified: 2026-12-23
reviewed: "2026-12-23T19:28:05+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [prompt-injection, durable-execution, agentic-development]
---

A March 2026 survey of agent memory reports one result from the MemoryArena benchmark. Swapping an agent's active memory for a long-context-only baseline ["dropped task completion from over 80% to roughly 45%"](https://arxiv.org/html/2603.07670#S2.SS4) on interdependent multi-session tasks. Which model, which memory system, how many sessions? The survey's sentence does not say.

The number still points at a real mechanism: what an agent writes down in one session decides what it can do in the next. That write is also a new way in for an attacker, as our piece on [prompt injection](/ai-ml-systems/prompt-injection/) found. We follow one fact from the session that writes it to the session that reads it, using Anthropic's memory tool as the worked example, then the three practices that keep the loop honest.

## TL;DR

- Agent memory is state an agent writes, manages and reads back across sessions: a ["write–manage–read loop"](https://arxiv.org/html/2603.07670#S2), in the survey's words, separate from the context window and the model's weights.
- In Anthropic's memory tool the model only asks for file operations on `/memories`; [your application runs them](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool) against storage you choose.
- It exists because a context window ends and summarising it loses detail. Memory keeps what must survive.
- Every write is a privileged operation: one bad write [pollutes later reads](https://arxiv.org/html/2603.07670#S2.SS1). Validate paths, cap sizes, expire old files and treat memory content as untrusted input.

## Agent memory is state the agent writes and reads back later

The survey by Pengfei Du formalises agent memory as ["a write–manage–read loop tightly coupled with perception and action"](https://arxiv.org/html/2603.07670). In its equations, a read function feeds memory into each action, and an update function writes the result back. That update ["is not a simple append operation"](https://arxiv.org/html/2603.07670#S2.SS1): the survey calls it writing and managing, so what is stored can change, not only grow.

Anthropic's documentation describes the same loop as a feature. Its memory tool ["lets Claude store and retrieve information across conversations in a directory of memory files"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool).

The survey sorts memory three ways. By [temporal scope](https://arxiv.org/html/2603.07670#S3.SS1): working, episodic, semantic and procedural. By [substrate](https://arxiv.org/html/2603.07670#S3.SS2): context-resident text, vector stores, structured stores, executable repositories and hybrids. By [control](https://arxiv.org/html/2603.07670#S3.SS3): heuristic, prompted self-control and learned. A file the model edits itself is context-resident text under prompted self-control, we infer.

What does not count: the conversation in the context window, which ends with the session, and knowledge in the model's weights, which the agent cannot edit at run time.

## One fact, followed from a write to a later read

The memory tool runs client-side. In Anthropic's words, ["Claude requests file operations, and your application runs them."](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool) We follow one fact, "the billing tests need a fixture reset", across two sessions.

```mermaid
%% title: One fact written to agent memory in session 1 and read back in session 2
flowchart LR
  S1["Session 1: task and tool results"] --> M1["Model"]
  M1 -->|"tool_use: create /memories/progress.md"| H["Your handler: validate path and size"]
  H -->|"write"| ST["Your storage: per-user directory or database keys"]
  ST -->|"read"| H2["Your handler"]
  P["Session 2: system prompt says view memory first"] --> M2["Model"]
  M2 -->|"tool_use: view /memories"| H2
  H2 -->|"tool_result: listing, then file text"| M2
  M2 --> A["Action that uses the fact"]
```

In session 1 the model emits a `create` call with a path and the file's text. Your handler checks the path, writes the file and returns a `tool_result`. The documentation is plain about where the data sits: ["memory lives entirely in your application"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool).

In session 2 the API has added an instruction to the system prompt that begins "ALWAYS VIEW YOUR MEMORY DIRECTORY BEFORE DOING ANYTHING ELSE." The model calls `view` on `/memories`, gets a listing up to 2 levels deep, then views the file. The fact is back in the context window as tool output, not as model knowledge.

## The six commands and the limits on each read

The tool is configured with one entry, `{"type": "memory_20250818", "name": "memory"}`, and offers [six commands](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool#tool-commands):

| Command | Parameters | What it does |
|---|---|---|
| `view` | `path`, optional `view_range` | Lists a directory, or returns a file with line numbers |
| `create` | `path`, `file_text` | Writes a new file |
| `str_replace` | `path`, `old_str`, `new_str` | Replaces one string in a file |
| `insert` | `path`, `insert_line`, `insert_text` | Inserts text after a line; `0` inserts at the start |
| `delete` | `path` | Removes a file or directory |
| `rename` | `old_path`, `new_path` | Moves a file |

The read path has limits that shape what comes back. Per the documentation:

- a directory listing goes up to 2 levels deep;
- a file longer than 16,000 characters is truncated, and the model pages through the rest with `view_range`;
- a file of more than 999,999 lines returns an error.

Each read costs input tokens in the session that reads it, we infer, because the result is placed in the context. A memory file that grows without a cap makes every later session pay for it.

## Where agent memory shows up: long-running work across sessions

Anthropic lists three uses: keeping project context across agent sessions, applying lessons from past interactions to new tasks, and building a knowledge base over time.

Its documentation spells out one pattern for [multi-session software development](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool). An initializer session writes a progress log, a feature checklist and a pointer to the setup script. Each later session reads those files first and updates them at the end. The rule it gives: ["Mark a feature complete only after end-to-end verification confirms it works, not when the code is written."](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)

The survey collects earlier evidence, each from a different setup. In Generative Agents, a simulated town of 25 characters, removing reflection made behaviour degenerate ["within 48 simulated hours"](https://arxiv.org/html/2603.07670#S2.SS4). The [domains it surveys](https://arxiv.org/html/2603.07670#S6) include personal assistants, software engineering agents, game agents and multi-agent collaboration.

These results cannot be ranked against each other. They differ in task, model and metric, and each comes from its own paper.

## Why agents need memory: the context window ends, and summaries drop detail

Two forces push systems toward memory. A session's context window is finite, and the usual fix for a full window loses information.

The survey's verdict on bigger windows: extending them ["to 100k+ tokens [...] delays the problem but cannot eliminate it"](https://arxiv.org/html/2603.07670#S4.SS1). Compressing the conversation instead has its own cost, which the survey names summarisation drift: ["Each compression pass silently discards low-frequency details."](https://arxiv.org/html/2603.07670#S4.SS1)

Anthropic's documentation separates the tools that manage a long run. Context editing clears specific tool results on the client. Compaction ["automatically summarizes the whole conversation on the server"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool) near the window's limit. For long-running agents it suggests both: compaction keeps the active context small, and memory ["preserves the information that must survive summarization"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool).

The trade-off pair is context size against recall. A smaller window is cheaper per call but forgets; memory restores selected facts, at the cost of a read per session and a store someone must keep correct.

## What the 80% to 45% result was measured under

The headline number deserves its conditions. This is what the survey's text gives, and what it leaves out:

| Condition | As the survey reports it |
|---|---|
| Benchmark | MemoryArena |
| Tasks | interdependent multi-session tasks |
| With an active memory agent | over 80% task completion |
| Long-context-only baseline | roughly 45% |
| Model and version | not reported in the sentence cited |
| Memory system | not reported in the sentence cited |
| Sessions per task, context length | not reported in the sentence cited |
| Date | survey v1, 8 March 2026 |

The same survey's [summary table](https://arxiv.org/html/2603.07670#S3.SS4) adds that models near saturation on the LoCoMo benchmark drop to 40–60% on MemoryArena. Read together, the two lines say multi-session tasks are harder than long-conversation recall. They do not say how much any one memory design contributes.

## Practice one: treat every memory write as privileged

A memory write outlives the session that made it, so a bad one keeps acting. The survey warns that ["one bad write can pollute the store for many steps downstream"](https://arxiv.org/html/2603.07670#S2.SS1).

The worst bad write is one an attacker chose. Text in a web page or email can ask the agent to save an instruction, and the next session reads it as trusted memory. OWASP's prompt injection entry makes [treating memory writes as privileged operations](https://genai.owasp.org/llm2026/llm012026-prompt-injection/) its mitigation 9, citing a proof of concept against Gemini. Our [prompt injection](/ai-ml-systems/prompt-injection/) piece places memory among the three properties that make injection persist.

What this means in a handler, we infer from those two Sources:

- record where each write came from: the session, and whether untrusted content was in context;
- ask a human to confirm writes made after the agent read untrusted content;
- strip secrets before writing. Anthropic notes Claude ["usually refuses"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool) to store sensitive data, and recommends validation for stronger guarantees.

The cost is friction: fewer automatic memories, and a review step for some.

## Practice two: contain every path and cap every file

Your handler runs whatever path the model sends, so it must refuse paths that leave the memory directory. Anthropic's example is [`/memories/../../secrets.env`](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool#path-traversal-protection). It lists the checks:

- require the `/memories` prefix;
- resolve to a canonical path and confirm it stays inside;
- reject `../` and `..\`;
- watch for URL-encoded forms such as `%2e%2e%2f`.

A minimal check, our own code, in Python:

```python
from pathlib import Path
from urllib.parse import unquote

ROOT = Path("/srv/agent-memory/user-123").resolve()

def resolve_memory_path(requested: str) -> Path:
    path = unquote(requested)
    if not path.startswith("/memories"):
        raise ValueError("path outside /memories")
    target = (ROOT / path.removeprefix("/memories").lstrip("/")).resolve()
    target.relative_to(ROOT)  # raises ValueError if target escaped ROOT
    return target
```

Then cap sizes. The documentation advises tracking file sizes, capping how large a file can grow and capping what `view` returns, so the model pages with `view_range` instead.

## Practice three: expire old memories and keep the rest coherent

A memory that was true last month can be wrong today. The survey puts it bluntly: ["Stale or hallucinated recall can be worse than no recall at all."](https://arxiv.org/html/2603.07670#S2.SS3)

Anthropic's advice is to periodically delete memory files that have not been accessed in a long time. Its prompting guidance adds a note asking the model to keep the folder ["up-to-date, coherent and organized"](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool).

Reflection, where the agent writes lessons about its own past runs, carries a sharper risk. The survey calls it ["self-reinforcing error"](https://arxiv.org/html/2603.07670#S4.SS3): a wrong lesson, once stored, shapes the next run that would have corrected it. We infer a practical guard from this: store the evidence beside the lesson, such as the test result or the ticket, so a later session can check it.

The cost is lost history. Expiry deletes some facts that would have helped; a short expiry trades recall for freshness.

## What agent memory is not

It is not a longer context window. The window holds one session and is gone when it ends. Memory is a store outside the session that the agent chooses to write.

It is not retrieval-augmented generation (RAG) over a document set, though it often uses the same machinery. In agent memory the store holds ["living interaction records"](https://arxiv.org/html/2603.07670#S4.SS2), not encyclopedia articles, and the agent writes it as well as reads it.

It is not compaction or context editing. Those manage the current session's window. Memory carries selected facts into the next session.

It is not fine-tuning. The survey treats [parametric memory](https://arxiv.org/html/2603.07670#S4.SS6), knowledge stored in weights, as a separate mechanism; the memory tool never changes the model.

## What understanding agent memory makes possible

You can design an agent's memory as you would any store with an untrusted writer. Decide who may write, what a write must carry, how large it may grow and when it expires, before the first session runs.

You can also measure it honestly. Recall benchmarks show whether a fact comes back; multi-session task benchmarks such as MemoryArena show whether it helps finish the work. Report the model, the memory design and the session count beside any number.

Start small: one progress file, a path check, a size cap and an expiry job. An agent that writes down what it verified, and checks it next time, picks up long work where it left off.

## Sources

- [Memory tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool), Anthropic, Claude Platform documentation
- [Memory for Autonomous LLM Agents: Mechanisms, Evaluation, and Emerging Frontiers](https://arxiv.org/html/2603.07670), Pengfei Du, arXiv 2603.07670 v1, 8 March 2026, CC BY 4.0
- [LLM01:2026 Prompt Injection](https://genai.owasp.org/llm2026/llm012026-prompt-injection/), OWASP Gen AI Security Project, mitigation 9
