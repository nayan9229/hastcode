---
# Skeleton from Lead w3ntvbx5 (netflixtechblog.com), picked 2026-12-21.
# Follows docs/editorial/case-study-writing-guide.md. published and reviewed
# are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Netflix's AI agent sandbox: how it secures agents where they run"
description: "Netflix wraps each AI agent in an OS sandbox behind a proxy that holds its identity, and trades team-written allowlists for central policy."
kind: case-study
vertical: infrastructure-cloud
tags: ["ai-agents", "sandboxing", "security", "netflix"]
published: "2026-12-18T10:00:33+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T10:31:53+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [openshell, composio-credential-isolation]
---

Netflix lets developers pick their own agent harnesses and models, so [its attack surface was "effectively unbounded"](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). Its answer, published on 15 December 2026, leaves agents where they already run: laptops, VMs and Pods. An OS-native sandbox wraps each agent, and a proxy outside it attaches the agent's identity, so the agent never holds valid credentials. This is how the parts fit, which policy designs Netflix dropped, and what an agent can still reach.

## TL;DR

- Netflix's agent sandbox is a wrapper, not a platform. [Bubblewrap on Linux or a restricted seatbelt profile on macOS](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) isolates the agent process, and a man-in-the-middle proxy outside it handles its L4/L7, TLS and DNS traffic.
- Netflix built it because agents [inherit a developer's trust without the developer's judgment](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), and a dedicated agent platform would have meant migrating VMs, Pods and laptops first.
- The proxy attaches the agent's own identity, and a central collector records its activity. A control plane can [narrow one agent to a single HTTP method, path or GraphQL mutation, or terminate it](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7).
- The price: by default the agent still shares the developer's host, with a VM kept for riskier work. The surprise: per-team allowlists kept growing even with learn mode, and Netflix has [mostly moved away from escalation zones](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), so the platform now owns policy.

## The sandbox at a glance: a data plane on the host, a control plane in the centre

The diagram is ours, redrawn from the text of Netflix's post; Netflix's own figures are in [the original](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). What each part holds comes from the post. The blast radius under each part is our inference, as are the terminate path and the proxy-to-collector edge, and the sections below say where the post is silent.

```mermaid
%% title: Netflix's agent sandbox, data plane and control plane (redrawn from Netflix's description; blast radius, terminate path and collector edge are our inference)
flowchart TB
  subgraph Host["Data plane: one host, a laptop, VM or Pod"]
    subgraph Box["Sandbox: bubblewrap on Linux, seatbelt on macOS; own network, filesystem and procfs"]
      Agent["Agent process, any harness. Holds: no valid credentials. If compromised: only what policy lets through, as its own identity"]
    end
    Proxy["MITM proxy: L4 and L7, TLS, DNS. Holds: the agent's identity. If compromised: everything that identity may do"]
    Mgmt["Management server: coordinates sandbox and proxy, applies new policy"]
  end
  subgraph Central["Control plane: central"]
    Policy["Policy control plane: protobuf schema, YAML or JSON, per agent. Holds: policy. If compromised: every agent's limits"]
    Collector["Central collector. Holds: fleetwide activity records"]
  end
  Services["Internal services"]
  Agent -->|"network traffic"| Proxy
  Proxy -->|"allowed requests, identity attached"| Services
  Policy -->|"new policy, or terminate"| Mgmt
  Mgmt --> Box
  Mgmt --> Proxy
  Proxy -.->|"infrastructure-level activity"| Collector
```

Read it top to bottom. The data plane carries the agent's traffic: the sandboxed process, then the proxy, then the services it calls. The control plane decides what that path allows and keeps a record of what crossed it. After the problem and the options Netflix weighed, Steps 1 to 3 walk the sandbox, the proxy and the control plane. Two sections then cover the policy designs that fell short.

## Why securing one harness at a time could not keep up

Netflix uses agents both for [internal productivity and in member-facing workflows](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). [The post puts the risk in one line](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7): "When agents act on a developer’s behalf, they inherit that trust without the judgment the developer would bring." Developers also choose their own harnesses and models. Security built into one harness would have to be rebuilt for every other.

So the team defined the goal instead of a product. In Netflix's terms, an agent is secure when ["It has a unique identity"](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), when "Its activity is observable fleetwide", and when its critical policies "are enforceable fleetwide". The post's example of such a policy is that no agent should be able to do a named harmful action.

Each property answers an operator's question. Who did this? What did it touch? Can we stop it everywhere at once?

[A dedicated agent runtime platform would guarantee all three](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). It would also mean moving VMs, Pods and laptops onto it, which takes significant time. Netflix chose to guarantee the properties "in the runtimes where agents are already running".

## An OS sandbox by default, and a VM for higher-risk work

By default Netflix runs agents in an OS-native sandbox on the user's own machine, with access to the host, and keeps a [fully independent VM for higher-risk cases](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). The default tier is paired with detection and monitoring. Netflix calls the sandbox "one control among several rather than the only one".

A VM for everyone lost because it would defeat what the post calls "meeting agents where they are". Netflix names the work that needs the real host: [debugging launchd and systemd configuration, building with bespoke laptop toolchains, and developing iOS and native macOS apps](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). The macOS and iOS apps, the post adds, can't be cross-compiled from a Linux container or VM.

The trade is risk against toil. A VM is the stronger boundary. We infer that forcing it on host-bound work would push that work out of the sandbox altogether, where no control applies. A weaker boundary that every agent sits inside beats a stronger one that developers route around.

## Harness sandboxes and OpenShell lost on fit and timing

The built-in sandboxes of [Claude Code](https://code.claude.com/docs/en/sandboxing) and [Codex](https://learn.chatgpt.com/docs/sandboxing?surface=app) each protect one harness, and Netflix needed one design for all of them. The post gives [three reasons for rejecting harness-native sandboxes](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). Each is specific to its harness, while Netflix wanted one design for coding and non-coding agents alike. Neither integrates with Netflix's authentication and authorization. Neither offers central observability or policy management.

[OpenShell](https://github.com/NVIDIA/OpenShell), an open-source runtime for autonomous AI agents, has [a very similar architecture](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), Netflix says. It lost on timing: none of the projects Netflix knew of were mature. Most of the work also went into Netflix-specific requirements and integrations. Netflix's example is credential brokering: few external sandboxes broker mTLS certificates, which keep credentials out of the sandbox while still enabling what Netflix calls a critical authentication primitive. Our [OpenShell profile](/infrastructure-cloud/openshell/) walks its gateway and supervisor.

Netflix says it prefers a market product every time one is cheaper than what it could build. Migrating to one [stays possible](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), but the return is not yet clearly justified.

## Step 1: bubblewrap or seatbelt wraps the agent process

On Linux, Netflix launches the agent inside bubblewrap, which gives it [its own network, filesystem and procfs](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). On macOS, it applies a restricted seatbelt profile. Procfs is `/proc`, the kernel's view of running processes; we infer a private copy hides the host's other processes from the agent.

[Bubblewrap](https://github.com/containers/bubblewrap#user-namespaces) builds its sandbox from Linux user namespaces, so any user can run it without root. Anthropic's sandbox-runtime, which inspired Netflix's wrapper, [uses bubblewrap on Linux and `sandbox-exec` with generated Seatbelt profiles on macOS](https://github.com/anthropics/sandbox-runtime#how-it-works).

The original agent process starts inside the wrapper. Two components stay outside it: the proxy and a management server.

The harder part was making it the default. The team [found the major agent entry points](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) and wired the sandbox into each harness's startup. Claude Code, for example, reaches Netflix developers as a wrapper script, which the team changed to include sandbox startup. Because the sandbox is workload-agnostic, coverage for the major workloads came quickly.

What breaks here is work that needs something the sandbox hides. A job that [needed SSH to troubleshoot was denied the SSH key](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) by default. Netflix did not roll back. It gave users an opt-out and collected their reasons. Most agents stayed covered, the reasons became a list of fixes, and the fixes became new sandbox settings and concessions for specific use cases.

The post publishes no profile: not which paths are visible, which are writable, or how the seatbelt profile reads.

## Step 2: the proxy carries the identity, so the agent carries no credentials

The agent holds no valid credentials because a [man-in-the-middle (MITM) proxy outside the sandbox attaches the agent's unique identity](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) to its traffic. A MITM proxy terminates TLS (decrypts the connection), so it can read and change each request before passing it on.

Netflix's proxy handles traffic at L4, the transport layer of TCP connections, and at L7, the application layer of HTTP requests. It also handles TLS and DNS, and can enforce network access policy. Since the agent has its own network, we infer the proxy is its only route out.

The post does not say how the identity is presented. Its OpenShell comparison mentions brokering mTLS certificates outside the sandbox, so we infer the proxy presents a per-agent client certificate on the agent's behalf. We also infer that the sandbox trusts a certificate authority the proxy controls, since the proxy must read TLS traffic. The post states neither.

Walk the blast radius. A compromised agent can still do whatever its policy allows, under its own name. It cannot copy a token into a log, a prompt or another machine, because it never had one. The unique identity is also what lets Netflix write [narrowly scoped authorization rules](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) for one agent, not for the developer who launched it. The proxy is now the part worth attacking: we infer that whoever controls it holds everything that identity may do.

## Step 3: a collector records and a control plane narrows

Netflix writes agent policy in [a custom protobuf schema, represents it as YAML or JSON, and applies it per agent](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) through a central control plane. [Protobuf](https://protobuf.dev/) is Google's language-neutral format for structured data; a schema in it gives every policy the same typed shape. A policy can hold an agent to a single HTTP method, path or GraphQL mutation, or terminate the agent.

Here is an example of our own, not Netflix's. An agent that only files tickets could be held to one GraphQL mutation. A request to delete a ticket then fails at the proxy, whatever the model decided.

The management server, outside the sandbox, coordinates the sandbox and the proxy and [propagates new policies](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) to them. We infer that it runs on the same host, since it drives both.

The collector is the observability half. Each agent's [infrastructure-level activity goes to a central collector](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) for introspection. The post's test of fleetwide observability is what an agent connected to, what it asked for, and whether policy allowed it. We infer the proxy is the main source, since every connection crosses it.

This is the control plane in the operator's sense. It changes what the data plane allows; it does not carry requests. The post does not say what a proxy does when the control plane is unreachable: keep its last policy, or fail closed.

## Why deny-by-default allowlists failed: approvals became the policy

Netflix's deny-by-default allowlists failed because every new access needed explicit approval, approval requests interrupted owners' agents continuously, and most approvals widened the list. The first design let [owners of agentic workloads set network-level policy](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7).

A learn mode watched an agent's behaviour for days or weeks. It then turned what it saw into a durable deny-by-default policy. Every new access then had to be explicitly approved, through a UI, Slack or the command line.

The result, [in Netflix's account](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), was an ever-growing allowlist, because most people chose "approve". Learn mode did not fix it.

We infer why. Learn mode records what an agent did last week, not what it should do. A coding agent's next task reaches new hosts by design, so the learned list is stale on the first new task. Each prompt then asks an owner to judge a request they cannot assess in the moment. "Approve" is the answer that unblocks the work. The cost lands as toil on every owner, and the risk drifts back up one click at a time.

## Why command-level zones fell short too

Netflix next tried zones: [named sets of policy boundaries an agent can escalate a command into](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). A `networkless` zone forbids all network access. A `full_network` zone allows unrestricted network access under the owner's identity. A policy could say that `/usr/bin/git` may run in `full_network`.

Agents were taught to call `sandbox escalate` with a zone and a command. Netflix likens it to sudo for sandbox policy.

Zones fell short as well. Command-level policy was as ambiguous and broad as network-level policy, agents escalated inconsistently, and the confusion passed to the human. Netflix has [mostly moved away from this mechanism at scale](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7).

What replaced both is ownership. The platform, not each team, now owns policy. Central collection gives it a view across the fleet, so when a real risk appears it can enforce a policy [quickly and everywhere](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). Only controls that prove useful are rolled out, and security no longer relies on owners to author and maintain policy.

The common confusion is that deny-by-default is always the safe choice. In our reading of Netflix's account, it failed because the people asked to keep it narrow could not, and approving was the faster path.

## What it costs: a shared host, opt-outs and a platform team's toil

The first cost is the boundary. By default an agent runs on the developer's machine [with host access, paired with detection and monitoring](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7). We infer that whatever the sandbox profile exposes, such as the files a coding agent needs, stays within a compromised agent's reach. Netflix manages that risk with the VM tier and with detection, not with the sandbox alone.

The second is coverage. The opt-out kept workflows running, and every opted-out agent runs without the wrapper until a setting covers its case. The post gives no count of opt-outs.

The third is where the work sits. Policy moved from teams to the platform, so teams lose the fine control the first design offered. The platform team carries the toil: a startup hook per harness entry point, the proxy, the collector, and each new control. Netflix wanted owners to stop authoring policy, and this is what that buys.

Netflix publishes no money figures: no proxy cost, no added latency per request, no staff time. We have none to offer either.

## The evidence, and what Netflix leaves out

The post's evidence is qualitative. Coverage for the major workloads [came quickly](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), the opt-out reasons produced a list of fixes, deny-by-default was abandoned, and zones were mostly dropped. The only duration in the post is learn mode's "days or weeks".

It publishes no numbers: no count of agents or harnesses covered, no share of agents opted out, and no proxy latency. It reports no incidents the collector or the policies caught.

The 3 a.m. questions also go unanswered. The post does not say what pages a person, how long a terminate takes to reach an agent, or what happens when the control plane is down. It does not say how an identity is issued, or how long activity records are kept.

## What it makes possible

Netflix's next steps are [stricter isolation such as VMs, closing the gaps that keep some workloads out, and platform-level policies](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7) that are frictionless for users while meaningfully reducing risk. Migration to an open-source framework such as OpenShell [remains a possibility](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7).

The lesson travels to any fleet where developers bring their own agents. Wrap the agent at its entry point, so the sandbox is the default and not a choice. Take credentials out of the process and attach identity outside it, so a leaked context holds nothing reusable. Collect activity centrally before writing policy, so policy follows observed risk. Keep an opt-out, and treat each reason as a bug report.

Start with one measurement. Count the credentials an agent process on your fleet can read today: tokens in environment variables, keys in the home directory, cloud profiles. Inside Netflix's sandbox that number is meant to be zero, and no agent had to move to get there. What could go right is a fleet where any developer can try any harness, and a platform team can still see each one and stop it.

## Sources

- [Isolating, observing and controlling AI agents](https://netflixtechblog.com/isolating-observing-and-controlling-ai-agents-c8f6e4c505e7), Alex Burnos, Ian Haken, Josh Leder, Justice Cassel and Scott Behrens, Netflix TechBlog, 15 December 2026
- [bubblewrap](https://github.com/containers/bubblewrap), containers project on GitHub
- [sandbox-runtime](https://github.com/anthropics/sandbox-runtime), Anthropic on GitHub
- [Bash sandboxing overview](https://code.claude.com/docs/en/sandboxing), Claude Code documentation, Anthropic
- [Sandbox](https://learn.chatgpt.com/docs/sandboxing?surface=app), ChatGPT Learn (ChatGPT and Codex), OpenAI
- [OpenShell](https://github.com/NVIDIA/OpenShell), on GitHub (now ai-openshell/openshell, part of the CNCF)
- [Protocol Buffers](https://protobuf.dev/), Google
