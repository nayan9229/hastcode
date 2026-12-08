---
# Skeleton from Lead cuflad4q (Meta Engineering, ML Applications), picked 2026-12-08.
# Follows docs/editorial/case-study-writing-guide.md; the Author's check list
# is in the review queue. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "ASEA: how Meta's agents reclaim ads inference capacity"
description: "Meta's ASEA agents tune autoscaling, load balancing and unused deployments in its ads fleet, but every change waits for an engineer and a canary."
kind: case-study
vertical: infrastructure-cloud
tags: ["autoscaling", "capacity-planning", "ai-agents", "inference", "meta"]
published: "2026-12-08T09:57:43+05:30"
verified: 2026-12-08
reviewed: "2026-12-08T11:33:25+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

A new ads ranking model at Meta needed [about twice the compute per request](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) of the one it replaced, and launched with no additional inference capacity. Part of the room came from a setting that looked harmless. The model's autoscaling policy held capacity for six hours after each daily peak. Historical traffic showed that kept capacity high after demand fell, and a one-hour window let it follow demand down. This piece shows how Meta's Ads Serving Efficiency Agent (ASEA) and its encoded skills help engineers find capacity like that. It also shows why every change ASEA drafts still waits for an engineer and a canary, and what that gate costs.

## TL;DR

- ASEA is [a top-level orchestration agent](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) that looks for spare capacity in Meta's ads inference fleet and drafts the configuration changes that would release it.
- Meta built it because [capacity drifts](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): models, hardware and traffic change, conservative defaults strand capacity, and hand-tuned values go stale faster than engineers can revisit them.
- It has [three layers](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): a unified data substrate, encoded domain skills that include when not to act, and subagents that draft changes. An engineer approves each one before it rolls out through a monitored production canary.
- The price is a human queue: Meta says its agents [find efficiencies faster than they can be proven safe](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Even so, ASEA [contributed to about two-thirds of a capacity efficiency target](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) in its first four months.

## ASEA at a glance: three layers above a human gate

The diagram is ours, redrawn from the text of Meta's post; Meta's own figures are in [the original](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). The line that matters to an operator is the boundary between the two boxes. Everything above it reads telemetry and writes drafts. Only an engineer's approval moves a change across.

```mermaid
%% title: How ASEA turns fleet telemetry into a canaried change (redrawn from Meta's description)
flowchart TD
  subgraph Agent["Agent side: reads and drafts, never changes production"]
    Data[("Layer 1: unified data substrate")]
    Skills["Layer 2: encoded domain skills, including when not to act"]
    ASEA["Layer 3: ASEA prioritizes deployments by potential impact"]
    Subs["Subagents: autoscaling, load balancing, retirement, regression detection"]
    Draft["Drafted change with its evidence, or no change"]
  end
  subgraph Prod["Production: changes only through people and canaries"]
    Eng["Engineer or deployment owner approves"]
    Canary["Production canary, monitored by engineers"]
    Fleet["Ads inference fleet"]
    Back["Roll back"]
  end
  ASEA --> Subs
  Data --> Subs
  Skills --> Subs
  Subs --> Draft --> Eng --> Canary -->|"healthy"| Fleet
  Canary -.->|"health declines"| Back
  Fleet -->|"telemetry"| Data
  Eng -.->|"findings update skills"| Skills
```

The sections walk it top to bottom: the data, the skills, the orchestrator and its subagents, then the four jobs the subagents do. The gate at the bottom gets its own section, because that is where a person is paged.

## Why capacity drifts away from what models need

An inference fleet needs spare capacity for traffic spikes, latency and reliability. Meta's goal is [to separate that headroom from capacity nobody needs any more](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), not to remove all slack.

The line moves. [Meta's example](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): a model architecture change can turn an accelerator-bound deployment into a CPU-bound one. A scaling policy still tracking accelerator utilization then watches the wrong resource and needs recalibrating.

The post names three other leaks. Long scale-down windows keep capacity after a peak. Uneven routing overloads some servers while others idle. Unused deployments keep their reservations. None of them breaks anything. Each [accumulates gradually](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), which is why Meta treats efficiency as a continuous job, not a one-time setting.

The cost lands in two places. At the scale of Meta's ads recommendations, [even slightly more capacity than needed](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) can significantly raise resource use and power consumption. The post gives no dollar or megawatt figure, so we cannot price it.

## Why agents, and not more scripts or more hand-tuning

Meta weighed the two usual answers. Conservative defaults keep models reliable, but settings built for the most headroom-hungry models [can leave excess capacity on other models](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Manual tuning cannot keep pace, because the optimal value goes stale soon after it is set.

Scripts are not replaced. They still run the telemetry queries, load tests and health checks. What they cannot do is interpret the result per deployment. [Meta's example](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): low compute utilization looks like excess capacity, but if memory bandwidth limits throughput, cutting capacity is the wrong move.

Meta gives [three reasons](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) the work suits agents. It is read-intensive, pulling data from several systems. It is pattern-driven and parallel across the fleet. And it is verifiable against deployment size, system health and reclaimed capacity.

The third is the deciding argument. In Meta's words, ["If a result can’t be checked, the task can’t be safely delegated."](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) We read that as the boundary of ASEA's scope: it works on capacity because capacity has a meter.

## Layer 1: one data substrate for every investigation

Before ASEA, engineers [assembled the evidence from several monitoring systems](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). The unified data substrate gives every subagent one view of capacity allocations, latency, routing, load-test results, autoscaling behaviour, resource utilization and serving-system configurations.

The point is consistency. Two investigations of the same deployment start from the same numbers. Meta does not name the systems underneath.

Meta [decouples data access, domain logic and agent execution](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) so that each can be updated alone. We infer the practical gain: a new telemetry source reaches every subagent without rewriting their skills.

## Layer 2: domain skills that say when not to act

A domain skill is an engineer's decision rules written down. Each one specifies [which signals to query, how to evaluate them, what output to produce, and when not to recommend a change](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/).

The last part is the unusual one. Recording exclusions, Meta writes, ["prevents agents from repeatedly pursuing plausible but invalid optimizations."](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) A test that showed no change was needed becomes part of the skill. Without it, we infer, an agent would rediscover the same tempting idea on every pass, and an engineer would reject it every time.

Skills also store [how to derive a value, not the value itself](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). A threshold typed in by hand goes stale. A rule that computes it from current evidence does not.

## Layer 3: subagents that draft, never deploy

ASEA [prioritizes deployments by potential impact](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) and hands each one to subagents for autoscaling, load balancing, deployment retirement and regression detection. A subagent gathers evidence and drafts a configuration proposal, or concludes that no change is needed.

Meta calls this bounded authority. The subagents can propose, but ["none can change production on its own."](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) The post does not say how many subagents exist. It lists more areas than these four, including traffic routing, container sizing, capacity estimation and deployment topology.

The four jobs follow, one section each.

## Job 1: autoscaling thresholds and the scale-down window

An autoscaling policy decides when capacity is added and released. ASEA tunes [three parts of it](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): the load metric that drives scaling, the scale-up and scale-down utilization thresholds, and the scale-down window. The window sets how long recent demand keeps capacity in place.

The metric depends on the model and the hardware. Throughput may be limited by CPU, memory bandwidth, accelerator compute, power, network bandwidth or a latency target. Automated load tests push hosts to saturation and show which resource gives out first. Meta links them to [Kraken](https://www.usenix.org/conference/osdi16/technical-sessions/presentation/veeraraghavan), its 2016 system that load-tests with live user traffic.

The subagent first traces which settings really control capacity, across several configuration layers. It then compares the peak utilization measured in load tests with the configured threshold. If the evidence supports a higher threshold, it drafts one. If the model risks saturation, or a threshold cannot fix the bottleneck, [ASEA declines the change](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/).

In Meta's case study, historical traffic showed what a long window cost. To put a number on it, take a deployment whose demand halves within an hour of its peak (our number, not Meta's). A six-hour window holds peak capacity for about five extra hours each day.

## Job 2: choosing the load-balancing signal

A deployment must reserve capacity for its busiest replicas. If routing piles work onto a few, the fleet [pays for extra capacity even when average utilization looks safe](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/).

The fix is the signal the balancer uses. [Average CPU utilization hides short bursts and misses requests waiting on I/O](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), a problem Meta covered in [earlier work on tail utilization](https://engineering.fb.com/2024/07/10/production-engineering/tail-utilization-ads-inference-meta/). For some workloads, outstanding work divided by each machine's capacity measures load better. ASEA reads load counters, health signals and routing behaviour to pick the signal per deployment, and revisits the choice as conditions change.

[Meta's figure](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) shows an illustrative p95 (the [95th percentile](/distributed-systems/hdr-histograms-tail-latency/)) falling from 80% to 60%. The caption does not name the metric; we infer it is replica utilization, since a deployment is provisioned for its busiest replicas. Balancing moves work; it does not reduce it. The arithmetic is ours and assumes load spreads linearly: to bring the p95 back to 80%, you could run about a quarter fewer replicas (60 ÷ 80 = 0.75).

## Job 3: retiring unused deployments on three checks

Deployments outlive the experiments that created them. Finding quiet ones is [relatively straightforward](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/); proving them safe to delete is the hard part. ASEA treats missing traffic as ["a signal, not proof"](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), because traffic logs may be sampled or miss some request paths.

A deployment qualifies only if [all three hold](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/):

1. Utilization stays near zero across nearly all metric samples over a multi-week window.
2. Two independent telemetry streams both show zero traffic.
3. The deployment still holds allocated replicas.

Recently created deployments are excluded: they may show no traffic because nothing has been routed to them yet. The deployment's owner then approves the removal.

The blast radius explains the care. We infer that a wrong retirement takes out one model's serving path. It fails in the data plane, where live ads requests land. The post says the workflow [has helped reclaim otherwise stranded accelerator and CPU capacity](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). It gives no count of deployments retired.

## Job 4: catching regressions after a change ships

Gains erode. An engineer lowers a scale-up threshold during an incident; another tries a new load-balancing counter. Each is reasonable, and together they can ["quietly drain fleet efficiency"](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/).

ASEA [reviews fleet configuration changes once they reach production](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). It maps each change to the deployment it touched and compares demand before and after, allowing for ordinary traffic variation. When the evidence points to a likely regression, it sends a summary to the responsible engineers.

We infer this job closes the loop on the other three. A threshold ASEA raised last month can be lowered by hand tonight, and this subagent is what notices.

## The gate: an engineer, a canary and a rollback

Every proposal reaches [an engineer who must approve it](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Approved changes roll out through production canaries that engineers monitor and can roll back. A canary sends the change to a small slice of production first, so a bad change hurts a slice, not the fleet.

Read it as an operator. What ASEA changes is control-plane configuration: scaling policies, routing signals, whether a deployment exists. The failure, if one comes, lands in the data plane as lost capacity or latency. Meta notes that many control-plane changes [show their full effect only under live traffic](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), which is why the canary runs in production.

Nothing in the post heals itself today. [A person picks which deployments to canary](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), starts the canary, watches it and rolls back. The post does not describe what pages anyone. The rule for the person is in Meta's lessons: [never act on missing data alone](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/).

## Twice the compute on the predecessor's footprint

The case study is a ranking model needing [approximately twice the compute per request](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Deployed naively, it would have needed roughly twice the serving replicas, more than its capacity budget allowed.

Such work traditionally needed infrastructure expertise; here the modeling engineers ran the investigation themselves, with ASEA's domain skills and telemetry. ASEA's analysis showed inference used less than 25% of its latency budget. That spare latency paid for two changes:

| Change | What it did | Cost named |
|---|---|---|
| Coalesce requests into larger batches | Combined features from concurrent requests into contiguous batches, improving vectorization and cache efficiency | ["a small latency increase that stayed well within budget"](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) |
| Model-specific autoscaling policy | Load tests gave evidence for the metric and thresholds; the scale-down window went from six hours to one | None stated |

Together they cut required serving capacity by [about 50% against an unoptimized deployment](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Half of twice is one: the model launched on roughly its predecessor's footprint. Meta labels the units in its figure illustrative.

## What it costs: validation is the new queue

Meta names the main cost itself: ["Agents find efficiencies faster than we can prove them safe."](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) The bottleneck moved from finding capacity to validating changes.

The toil is real. Engineers still choose, trigger, monitor and roll back canaries by hand, and Meta calls manual testing [the biggest bottleneck to system optimization](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/). Multiple engineers could unknowingly run conflicting tests on one deployment.

The risk is rearranged, not removed. We infer that shorter scale-down windows and higher thresholds spend headroom that used to absorb surprises, so a spike after a fast scale-down meets less standing capacity. Batching spends latency budget the model had not used.

The money is missing. The post gives no figure for power, machines or dollars saved, and no cost for running the agents.

## The evidence: two-thirds of a target, and the gaps

The headline: in its first four months, ASEA [contributed to about two-thirds of the capacity efficiency target](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/) for the ads inference service. The second is the case study: twice the compute per request on roughly the old footprint.

Both need their caveats. "Contributed to" does not say what share is ASEA's alone. The post gives no size for the target, no fleet size, no count of deployments or subagents, and no actual threshold values. Its figures for thresholds, p95 and the case study are labelled illustrative. It publishes no rate of rejected proposals, rolled-back canaries or wrong retirements.

What it does show is a design with its safety checks named, and one launch that fitted a budget it would otherwise have doubled.

## What a gated agent makes possible

Meta's next step moves the gate into software. It plans [a deterministic, staged validation system](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/): an agent or engineer submits a narrow configuration patch and its expected outcome. Independent systems validate the patch and build a sequence of staged production tests. Exposure widens only after health and performance checks pass, and a failure at any stage triggers rollback. That system, not the proposing agent, is the sentinel. It caps total fleet exposure, prevents conflicting tests and gives operators a global stop. Engineers keep final approval.

Meta also plans to [feed production-validation and post-deployment outcomes back into the skills](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), and to cover more deployments, hardware and serving configurations.

For a Reader running their own fleet, the order is the lesson. Write down when not to act, and how each value is derived. Require two independent signals before deleting anything. Keep the agent on the read side of the line. Meta's [thin orchestrator](/ai-ml-systems/meta-thin-orchestrator/) keeps its routing deterministic in another domain. The cost is an approval queue. What could go right is a fleet whose headroom is recalculated every week, not set once and forgotten.

## Sources

- [From Domain Expertise to AI Agents: Scaling Ads Inference Fleet Optimization at Meta](https://engineering.fb.com/2026/12/07/ml-applications/from-domain-expertise-to-ai-agents-scaling-ads-inference-fleet-optimization-at-meta/), Bikash Sharma, Jinfu Leng, Michael Fulthorp, Aashik Gowda, Angineh Keshishian, Mia Gu, Patrick Tierney, Siyuan Xu, Eric Shan and Nathan Yan, Meta Engineering, 7 December 2026
- [Taming the tail utilization of ads inference at Meta scale](https://engineering.fb.com/2024/07/10/production-engineering/tail-utilization-ads-inference-meta/), Meta Engineering, 10 July 2024
- [Kraken: Leveraging Live Traffic Tests to Identify and Resolve Resource Utilization Bottlenecks in Large Scale Web Services](https://www.usenix.org/conference/osdi16/technical-sessions/presentation/veeraraghavan), Kaushik Veeraraghavan and others, Facebook, OSDI 2016
