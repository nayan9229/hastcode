---
# Skeleton from Lead xruelbaf (Kubernetes blog), picked 2026-12-03.
# Written to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Pressure Stall Information: measuring how long work waits"
description: "PSI records how long Linux tasks wait for CPU, memory or I/O, so you can tell a contended Kubernetes node or pod from a merely busy one."
kind: concept
vertical: infrastructure-cloud
tags: ["psi", "kubernetes", "linux", "cpu-throttling", "observability"]
published: "2026-12-02T17:36:53+05:30"
verified: 2026-12-03
reviewed: "2026-12-03T18:38:51+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [netflix-single-tenant-titus]
---

On 1 December 2026, the Kubernetes blog published [an experiment by Nitin Ware](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/), who works on latency-sensitive AI inference services. Ware held a test node to two CPUs and ran busy loops on it. With two loops in one pod, `kubectl top nodes` showed the worker at [2001m](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure), about two full CPUs, since m means [thousandths of a CPU](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#meaning-of-cpu). With six loops across three pods, it showed 2001m again. By that number the two runs were the same. By the kernel's count they were not. CPU pressure was 0.33% in the first run and 99.63% in the second, when ["almost all the time, some loop was waiting for a CPU."](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure) Utilization had hit the node's ceiling, so it could not show four extra loops queueing. This piece explains the number that did, Linux Pressure Stall Information, and how to read it beside utilization and throttling counters in Kubernetes.

## TL;DR

- **Pressure Stall Information (PSI)** is the Linux kernel's measure of [the share of time tasks are stalled](https://docs.kernel.org/accounting/psi.html#pressure-interface) waiting for CPU, memory or I/O. It measures how long work waits, not how busy the resource is.
- The kernel reports `some` (at least one task waiting) and `full` (every non-idle task waiting) as averages over 10, 60 and 300 seconds. Kubernetes exposes it per node, pod and container, [stable since v1.36](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/).
- It separates cases utilization merges. The same node at 2001m showed [0.33% CPU pressure in one run and 99.63% in another](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure). With one pod held by its own 500m limit, the node showed [75.23% with three quarters of its CPU idle](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure).
- What to do: compare pressure with each workload's own baseline, [not a universal threshold](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#using-psi-during-an-investigation), and check throttling counters before adding nodes. The cost is a baseline per workload and a small collection overhead.

## Pressure counts the time work waits, not the time it runs

[Johannes Weiner's kernel documentation](https://docs.kernel.org/accounting/psi.html), dated April 2018, starts from a cost. When CPU, memory or I/O is contended, workloads see [latency spikes, throughput losses and a risk of out-of-memory (OOM) kills](https://docs.kernel.org/accounting/psi.html). PSI measures that disruption.

The kernel writes one file per resource in [`/proc/pressure/`](https://docs.kernel.org/accounting/psi.html#pressure-interface): `cpu`, `memory` and `io`. Every **cgroup** (control group, the kernel's grouping of processes for resource control) on cgroup v2 has the same three, as [`cpu.pressure`, `memory.pressure` and `io.pressure`](https://docs.kernel.org/accounting/psi.html#cgroup2-interface).

Each file has two lines. In the kernel's words, ["The “some” line indicates the share of time in which at least some tasks are stalled on a given resource."](https://docs.kernel.org/accounting/psi.html#pressure-interface) A **task** is a thread the scheduler runs. The **full** line is the share of time in which [all non-idle tasks are stalled at once](https://docs.kernel.org/accounting/psi.html#pressure-interface). CPU cycles go to waste in that state, and a workload that stays there is thrashing. For CPU, the kernel calls full [undefined at the system level](https://docs.kernel.org/accounting/psi.html#pressure-interface) and reports zero. Inside a cgroup it [can be nonzero](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#appendix-reproducing-the-runs).

Each line carries `avg10`, `avg60` and `avg300`, the [percentage of time stalled](https://docs.kernel.org/accounting/psi.html#pressure-interface) over 10, 60 and 300 seconds. A fourth field, `total`, is the cumulative stall time in microseconds.

Time spent running does not count. A node whose CPUs are all busy, with no task left waiting, shows [almost no pressure](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure).

## How a runnable task turns into pressure

```mermaid
%% title: Where a runnable task's time goes, and which waits count as CPU pressure
flowchart LR
  R["Task ready to run"] --> L{"Container's CPU quota left this period?"}
  L -- "no" --> T["Throttled until the next period"]
  L -- "yes, or no limit" --> F{"A CPU free?"}
  F -- "yes" --> U["Runs: counted as utilization"]
  F -- "no" --> W["Waits in the run queue"]
  T --> S["At least one task waiting: counts toward some"]
  W --> S
  S --> A["avg10, avg60, avg300 in %; total in µs"]
```

Start at the left, with a task ready to run. If its container has a CPU limit and has spent this period's quota, it is **throttled** until the next period; the next section follows that path. Otherwise it needs a CPU. If one is free, the task runs, and that time shows up as utilization. If none is free, it waits in the run queue, the scheduler's list of tasks ready for a CPU. Any moment in which at least one task waits, [on either path](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure), counts toward `some`. The kernel turns those moments into the avg10, avg60 and avg300 percentages and the total in microseconds.

Ware's [setup](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure) puts numbers on the middle path. A [kind](https://kind.sigs.k8s.io/) cluster, which runs each Kubernetes node as a container, ran on a four-CPU machine. Its worker node was pinned to two CPUs. Each figure is the average of 12 readings taken 10 seconds apart, and Ware reads `some` avg10.

- **Run A**, one pod with two loops: each loop almost always finds a free CPU. `kubectl top`: 2001m. CPU pressure: [0.33%](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure).
- **Run B**, three pods with six loops on the same two CPUs: two run at a time, so four wait. `kubectl top`: 2001m. CPU pressure: [99.63%](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure).

The pods hide it too. In run B, `kubectl top pods` showed [616m, 667m and 708m](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure), modest for pods running two busy loops each. The three pods' [pod-level pressure](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure) read 69%, 99.73% and 99.79% in the last reading.

## A CPU limit can make pressure on a mostly idle node

Run C takes the throttled path. Ware went back to one pod with two loops and [set its CPU limit to 500m](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure), half a CPU. The worker used 517m, in Ware's words ["about 0.51 of its two CPUs, leaving three quarters idle"](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure). Yet node `some` avg10 averaged [75.23%](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure). The container's `container_cpu_cfs_throttled_periods_total` counter read [1905](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure): the loops had used up their quota and been throttled.

The kernel feature behind this is **CFS bandwidth control**. It grants a group [a quota of CPU time in each period](https://docs.kernel.org/scheduler/sched-bwc.html#cfs-bandwidth-control), 100 ms by [default](https://docs.kernel.org/admin-guide/cgroup-v2.html#cpu-interface-files). After that, ["Throttled threads will not be able to run again until the next period when the quota is replenished."](https://docs.kernel.org/scheduler/sched-bwc.html#cfs-bandwidth-control) Kubernetes describes a CPU limit as [a hard ceiling](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-limits-are-run), which the kernel enforces by making the container wait.

We infer why the figure lands near 75%. Two loops on two CPUs spend half a CPU's quota in the first quarter of each period. Both then wait out the other three quarters, and run C's reading shows that throttled waiting counts as pressure.

Ware draws the operational lesson: [adding node capacity would not reduce this pressure](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure) while the limit stays at 500m.

## Kubernetes reports pressure per node, pod and container

The kubelet has carried PSI since v1.33. It moved [from alpha in v1.33, through beta in v1.34, to GA in v1.36](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/#acknowledgements), GA meaning general availability. From v1.36 its `KubeletPSI` feature gate is [locked on](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/). You can read it two ways.

- **The Summary API.** The kubelet serves this JSON view of node, pod and container stats at `/api/v1/nodes/<node-name>/proxy/stats/summary`. Node CPU pressure sits at `.node.cpu.psi` and each pod's at [`.pods[].cpu.psi`](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#what-cpu-pressure-means). Containers, memory and I/O carry [the same fields](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/).
- **Prometheus.** The kubelet's `/metrics/cadvisor` endpoint exports [`container_pressure_cpu_waiting_seconds_total`](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#what-cpu-pressure-means), a counter of seconds spent waiting, with [memory](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/#observing-memory-pressure) and [I/O](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/#observing-i-o-pressure) versions.

The node needs [Linux 4.20 or newer](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/#requirements), built with `CONFIG_PSI=y`, and cgroup v2. Some distributions compile PSI in but switch it off, and need `psi=1` on the kernel command line. PSI is a Linux feature, so the kubelet [omits it on Windows nodes](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/#getting-started).

## Memory killers and benchmarks already act on pressure

Kubernetes is one reader of PSI among several. Facebook's PSI site says PSI ships in [Linux 4.20 and up](https://facebookmicrosites.github.io/psi/docs/overview), and describes oomd, a userspace tool that uses [PSI thresholds as triggers](https://facebookmicrosites.github.io/psi/docs/overview) to prevent out-of-memory conditions.

systemd ships the same idea. [systemd-oomd](https://www.freedesktop.org/software/systemd/man/latest/systemd-oomd.service.html#Description) polls PSI for the system and its cgroups, and picks a cgroup to kill when limits are exceeded. Its memory pressure limit [defaults to 60%](https://www.freedesktop.org/software/systemd/man/latest/oomd.conf.html#DefaultMemoryPressureLimit=), held for [30 seconds](https://www.freedesktop.org/software/systemd/man/latest/oomd.conf.html#DefaultMemoryPressureDurationSec=). It measures the share of a 10-second window in which all tasks in the group were delayed. We infer that this is PSI's `full` line.

From Android 10, [lmkd](https://source.android.com/docs/core/perf/lmkd), the low memory killer daemon, has a mode that uses PSI monitors to detect memory pressure. Android's docs say PSI gives [more accurate detection](https://source.android.com/docs/core/perf/lmkd) than the older vmpressure signals, which often included false positives.

Netflix uses PSI as a gate in its [Titus isolation benchmark](/infrastructure-cloud/netflix-single-tenant-titus/): a noisy-neighbour run counts only [once PSI shows real stalling](https://netflixtechblog.com/single-tenant-titus-vm-level-isolation-on-a-multi-tenant-container-platform-6d8b1909d163).

## Why utilization hides contention

Utilization is the number `kubectl top` shows, and [one of the first things Ware checks](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/). Three of its traits hide waiting, and each is reasonable on a normal day.

It has a ceiling. Utilization cannot exceed the CPUs a node has, so once they are full, extra demand shows up only as waiting. Run B's six loops read [the same 2001m](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure) as run A's two.

Its denominator can be wrong. Both runs showed `CPU(%)` at 50%, because Kubernetes [counted all four of the machine's CPUs](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#same-utilization-different-pressure) as the node's capacity.

Limits move the waiting into the pod. A limit is [a hard ceiling](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-limits-are-run), which, we infer, is its appeal: it keeps one pod from taking CPU its neighbours need. A CPU request, by contrast, [weights CPU time when containers compete](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-limits-are-run). The ceiling that protects neighbours made run C wait with three quarters of the node idle.

The kernel documentation names the trade-off this forces. Without a measure of contention, operators either [under-use their hardware or overcommit it](https://docs.kernel.org/accounting/psi.html) and suffer the disruptions. The GA post makes the same point for Kubernetes: a node below 100% CPU can have tasks facing [severe latency from scheduling delays](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/#beyond-utilization-why-psi).

## Practice one: compare pressure with each workload's own baseline

Ware's advice is plain: ["I wouldn't pick a universal PSI threshold."](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#using-psi-during-an-investigation) A level that is normal for a batch job could be a problem for a latency-sensitive API. So compare pressure with the workload's own baseline, and check whether it [rose with latency or queue depth](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#using-psi-during-an-investigation).

In practice, record each workload's usual `some` avg10 and avg60. Alert on a rise that moves with a user-facing signal, not on a fixed number. The windows help: the Kubernetes docs read `avg10` well above `avg300` as a recent spike, and a rising `avg300` as [a more serious, lasting issue](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/#understanding-psi-metrics). The `total` counter catches [spikes too short to move the averages](https://docs.kernel.org/accounting/psi.html#pressure-interface).

The costs: a baseline per workload, rebuilt when the workload changes. Collection is cheap but not free. In GA tests by SIG Node, the Kubernetes node team, on 4-core machines, the kubelet stayed [within 0.1 cores, or 2.5% of node capacity](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/#scenario-1-the-kubelet-overhead). The kernel's PSI tracking added [0.037 to 0.125 cores](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/#scenario-2-the-kernel-overhead) of system CPU, with one spike to 0.225 cores.

## Practice two: check throttling before you add nodes

Ware's investigation sorts pressure into [three cases](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#using-psi-during-an-investigation):

| Node utilization | Pressure | What it means | Where to look |
|---|---|---|---|
| High | Low (run A) | The work fits | Nowhere: utilization alone is not a problem |
| High | High (run B) | More runnable work than CPU | Other pods on the node, CPU requests, placement |
| Spare | High on one pod (run C) | Probably the pod's own CPU limit | Throttling counters |

The third case is the costly one to misread, because the usual fix, more nodes, [would not reduce the pressure](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#low-utilization-high-pressure). cAdvisor, whose metrics the kubelet serves at `/metrics/cadvisor`, exports two counters for it: `container_cpu_cfs_periods_total`, the [number of elapsed enforcement periods](https://github.com/google/cadvisor/blob/master/docs/storage/prometheus.md), and `container_cpu_cfs_throttled_periods_total`, the number of throttled ones. We infer a useful ratio: throttled periods over elapsed periods is the share of periods in which the container hit its limit.

The cost sits in the fix. Kubernetes enforces a limit as a ceiling and a request as [a weight](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/#how-pods-with-resource-limits-are-run). Remove the ceiling, and the pod's request alone sets its share on a contended node, so the request has to be right. We infer the trade: waiting inside the pod can become waiting in the pods beside it. Node and pod pressure show which one you got.

## Pressure is not utilization, load average or throttling

**Not utilization.** Utilization is time spent running; pressure is time spent waiting. Runs A and B had the same first and very different second.

**Not load average.** `/proc/loadavg` gives the [number of jobs in the run queue (state R) or waiting for disk I/O (state D)](https://man7.org/linux/man-pages/man5/proc_loadavg.5.html#DESCRIPTION), averaged over 1, 5 and 15 minutes. It counts tasks for the whole system and mixes CPU with disk. PSI measures time, per resource and per cgroup, over windows as short as 10 seconds. A load average cannot say which pod waits; pod-level PSI can.

**Not throttling.** Throttling counters count periods in which a limit held a container back: one cause. Pressure counts waiting from any cause. Run B's pressure came from six loops sharing two CPUs, and run C's from a limit. We infer that only run C's would show in the throttling counters, since it is the run where Ware set a limit.

## What reading pressure makes possible

With PSI beside utilization, you can tell a busy node from a contended one. You can tell a pod crowded by neighbours from one held back by its own limit. Each answer is one query: `.pods[].cpu.psi` in the Summary API, or `container_pressure_cpu_waiting_seconds_total` in Prometheus.

Software can act on it too. A program can register a [trigger](https://docs.kernel.org/accounting/psi.html#monitoring-for-pressure-thresholds), such as `some 150000 1000000` (150 ms of stall in a 1-second window), and wait on it with `poll()`. The kernel documentation names what such signals can drive: [load shedding, job migration, and pausing or killing low-priority batch jobs](https://docs.kernel.org/accounting/psi.html). systemd-oomd and lmkd are that idea in production.

You can rerun all three of Ware's runs. The [appendix](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/#appendix-reproducing-the-runs) uses kind v0.33.0 and Kubernetes v1.36.1 on a Linux host with cgroup v2 and at least four CPUs. The optimistic part: a node at full utilization is not a problem in itself. Keep it fully used while the work fits, and let each workload's pressure tell you when it stops fitting.

## Sources

- Nitin Ware, ["Beyond CPU Utilization: Using PSI to Diagnose Kubernetes Resource Contention"](https://kubernetes.io/blog/2026/12/01/using-psi-to-diagnose-kubernetes-resource-contention/), Kubernetes blog, 1 December 2026.
- Johannes Weiner, ["PSI - Pressure Stall Information"](https://docs.kernel.org/accounting/psi.html), Linux kernel documentation.
- Kubernetes, ["Understand Pressure Stall Information (PSI) Metrics"](https://kubernetes.io/docs/reference/instrumentation/understand-psi-metrics/), documentation.
- Maria Fernanda Romano Silva, ["Kubernetes v1.36: PSI Metrics for Kubernetes Graduates to GA"](https://kubernetes.io/blog/2026/05/12/kubernetes-v1-36-psi-metrics-ga/), Kubernetes blog, 12 May 2026.
- Kubernetes, ["Resource Management for Pods and Containers"](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/), documentation.
- Linux kernel documentation, ["CFS Bandwidth Control"](https://docs.kernel.org/scheduler/sched-bwc.html).
- Linux kernel documentation, ["Control Group v2"](https://docs.kernel.org/admin-guide/cgroup-v2.html).
- cAdvisor, ["Monitoring cAdvisor with Prometheus"](https://github.com/google/cadvisor/blob/master/docs/storage/prometheus.md).
- [kind](https://kind.sigs.k8s.io/), Kubernetes SIGs.
- Facebook, ["Getting Started with PSI"](https://facebookmicrosites.github.io/psi/docs/overview).
- systemd, [systemd-oomd.service](https://www.freedesktop.org/software/systemd/man/latest/systemd-oomd.service.html) and [oomd.conf](https://www.freedesktop.org/software/systemd/man/latest/oomd.conf.html) manual pages.
- Android Open Source Project, ["Low memory killer daemon"](https://source.android.com/docs/core/perf/lmkd).
- Linux man-pages, [proc_loadavg(5)](https://man7.org/linux/man-pages/man5/proc_loadavg.5.html).
- Samartha Chandrashekar and Nick Parker, ["Single-tenant Titus: VM-level isolation on a multi-tenant container platform"](https://netflixtechblog.com/single-tenant-titus-vm-level-isolation-on-a-multi-tenant-container-platform-6d8b1909d163), Netflix TechBlog, 22 October 2026.
