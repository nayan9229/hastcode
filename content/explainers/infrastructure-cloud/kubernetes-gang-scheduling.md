---
# Skeleton from Lead rqza5qzi (Kubernetes blog), picked 2026-12-21.
# Drafted to docs/editorial/concept-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Gang scheduling in Kubernetes: place every Pod in a group, or none"
description: "Kubernetes 1.38's gang scheduling makes kube-scheduler place a whole PodGroup or nothing, so a training job never holds half its nodes and waits."
kind: concept
vertical: infrastructure-cloud
tags: ["kubernetes", "scheduling", "gang-scheduling", "batch", "ai-training"]
published: "2026-12-17T10:08:11+05:30"
verified: 2026-12-21
reviewed: "2026-12-21T12:49:57+05:30"
author: kofi-lindqvist
related: [kueue-job-admission]
---

A training Job asks for 8 workers on one rack. Pod by pod, the default scheduler can start 7 and leave the eighth pending, and the 7 hold their nodes while the job cannot run. The Kubernetes project calls that outcome [resource wastage and potential deadlocks](https://kubernetes.io/blog/2025/12/29/kubernetes-v1-35-introducing-workload-aware-scheduling/). In Kubernetes 1.38, the same Job gets a different promise: [kube-scheduler places all 8 Pods in a single rack, or none of them](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#controller-integration-apis).

Kueue already decides [whether a Job may start at all](/infrastructure-cloud/kueue-job-admission/), by quota. It does not decide which nodes the Pods land on, and an admitted Job can still be half placed. This piece shows how kube-scheduler closes that gap, the objects that carry the decision, and what turning it on costs an operator.

## TL;DR

- **Gang scheduling** places a group of Pods [all or nothing](https://kubernetes.io/docs/concepts/scheduling-eviction/gang-scheduling/): at least `minCount` of them fit at once, or none is bound.
- kube-scheduler holds the group until enough Pods exist, places each one tentatively, and binds them only if the whole gang fits. Otherwise it reverts every tentative placement.
- In v1.38 the [whole workload-aware scheduling core is Beta](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/), Jobs can use it at Beta and Deployments at Alpha. GA is targeted for v1.39.
- Every feature gate is disabled by default, and so is the `scheduling.k8s.io/v1beta1` API group. Turning it on costs configuration, an upgrade check and headroom for whole gangs.

## What gang scheduling is

Gang scheduling means a group of Pods is scheduled [on an "all-or-nothing" basis](https://kubernetes.io/docs/concepts/scheduling-eviction/gang-scheduling/). The group is the unit, not the Pod. The threshold is `minCount`, the [minimum number of Pods that must be schedulable at the same time](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md) for the scheduler to admit the entire group.

In our words: the scheduler stops asking "where does this Pod fit?" and asks "where do these 8 Pods fit together?". If the answer is nowhere, the answer for each Pod is also nowhere, even when some of them would fit alone.

Two things do not count. A PodGroup with the `basic` policy skips the all-or-nothing check, and the scheduler [places as many of its Pods as it can](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md). And `minCount` is enforced only during scheduling. We infer that a Pod which dies later does not evict the rest of its gang.

## How kube-scheduler places a gang: hold, try, then all or none

The scheduler walks a gang through three states. The diagram is ours, drawn from the v1.38 post and the scheduling documentation.

```mermaid
%% title: One PodGroup through kube-scheduler, all or none
stateDiagram-v2
  [*] --> Held: Pods created
  Held --> Trying: PodGroup exists and Pods reach minCount
  Trying --> Trying: assume next Pod on a node
  Trying --> Bound: PlacementFeasible says the gang fits
  Trying --> Unschedulable: gang cannot reach minCount
  Unschedulable --> Trying: capacity frees, retry
  Bound --> [*]
```

**Held.** The `GangScheduling` plugin works at `PreEnqueue`. The group [does not enter the active queue](https://kubernetes.io/docs/concepts/scheduling-eviction/gang-scheduling/) until its PodGroup exists and at least `minCount` Pods have been created.

**Trying.** Each Pod is placed in memory and [temporarily assumed and reserved](https://kubernetes.io/docs/concepts/scheduling-eviction/podgroup-scheduling/) on its node. After each one, the `PlacementFeasible` extension point checks the group as a whole.

**Bound or not.** If the gang fits, every Pod binds. If not, the scheduler reverts the tentative assignments, and [none of the Pods are bound](https://kubernetes.io/docs/concepts/scheduling-eviction/podgroup-scheduling/). For the rack example, that is 8 Pods in one rack, or 0.

The mechanism moved in v1.38. Gang scheduling used to wait at a `Permit` gate. Now the plugin [no longer implements `Permit`](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#placementfeasible-is-now-a-configurable-extension-point) and works only through `PreEnqueue` and `PlacementFeasible`. We infer the gain: nodes are no longer reserved while the rest of a gang is still being tried in a later cycle.

## Three objects carry the decision

A gang is described by a Workload, run as PodGroups, and joined by each Pod. Since v1.37 the API is [`scheduling.k8s.io/v1beta1`](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md).

| Object | What it holds | Who writes it |
|---|---|---|
| Workload | Up to 8 `podGroupTemplates`, each with a name and a scheduling policy, `basic` or `gang` with `minCount` | The workload's owner: a controller, or you |
| PodGroup | One running instance of a template: its policy, copied at creation, and its status conditions | The Job or ReplicaSet controller, or you |
| Pod | `spec.schedulingGroup.podGroupName`, the group it belongs to | The Pod's controller, or you |

The sources are the [KEP](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md) and the [Workload API page](https://kubernetes.io/docs/concepts/workloads/workload-api/). A Pod's group is [immutable](https://kubernetes.io/docs/concepts/workloads/pods/scheduling-group/): once set, the Pod cannot move to another PodGroup. A Pod that names a PodGroup that does not exist yet stays Pending.

For Jobs, you write neither object by hand. The Job carries a `spec.scheduling` block, and the controllers [create the PodGroups at runtime](https://kubernetes.io/docs/concepts/workloads/workload-api/).

## Where gang scheduling shows up: Jobs, Deployments and racks

Three integrations put it in front of operators in v1.38.

**Jobs, Beta.** The post's example is a Job with `parallelism: 8`, a gang `minCount` of 8 and a rack topology constraint. When the gang cannot be placed, the Job controller sets a new [`SchedulingBlocked` condition](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#job-integration) and pauses Pod creation, instead of failing the Job.

**Deployments, Alpha.** The Deployment controller compiles `spec.scheduling` into one Workload, and the ReplicaSet controller [creates one PodGroup per active ReplicaSet](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#deployment-integration). Gang scheduling here requires the `Recreate` strategy: a `RollingUpdate` with a gang is [rejected](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#automatic-podgroup-management).

**Topology, Beta.** A gang can be pinned to one domain, such as a rack label. That turns "all or none" into "all in one rack or none". It is the blast-radius line for a training job: one rack's network, one rack's failure.

## Why the default scheduler needed a gang

kube-scheduler was built to place one Pod at a time. For a group, that means a Job [might be partially scheduled](https://kubernetes.io/blog/2025/12/29/kubernetes-v1-35-introducing-workload-aware-scheduling/), holding resources it cannot use. We infer the deadlock case: two half-placed jobs can each wait on nodes the other holds.

The fix existed outside the core for years. The KEP lists [Volcano, the co-scheduling plugin, Preferred Networks' plugin and Kueue](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md) as implementing gang scheduling outside kube-scheduler. Each was a second scheduler or a second set of objects to run.

Moving it into kube-scheduler gives one implementation, one set of conditions and one upgrade path. The cost is that the core now carries the logic, behind gates, until GA.

## Practice one: turn it on, and check the upgrade

Nothing in this piece runs by default. The v1.38 post says [all of these feature gates are disabled by default, and so is the `scheduling.k8s.io/v1beta1` API group](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#was-core).

| Feature | Stage in v1.38 | Feature gate |
|---|---|---|
| Gang scheduling, Workload and PodGroup APIs | Beta | `GenericWorkload` |
| Workload-aware preemption | Beta | `GenericWorkload` |
| Topology-aware scheduling | Beta | `TopologyAwareWorkloadScheduling` |
| CompositePodGroup API | Beta | `CompositePodGroup` |
| Job integration | Beta | `WorkloadWithJob` |
| Deployment integration | Alpha | `WorkloadWithDeployment` |

The table is ours, from the [post's summary](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#was-core). Two upgrade traps come with it. A custom scheduler config that still lists `GangScheduling` under `plugins.permit.enabled` makes [kube-scheduler fail to start](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#gang-scheduling). And topology scoring now evaluates only a share of placements by default; set `percentageOfPlacementsToScore: 100` to keep v1.37's behaviour.

## Practice two: read why a gang is waiting

When a gang cannot be placed, its Pods no longer each explain why. Their `PodScheduled` condition [points at the group](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#clearer-reasons-when-a-group-cannot-be-scheduled), with a message like `parent pod group "training-workers" is unschedulable`. The details live once, on the PodGroup.

For the on-call engineer, three readings answer most pages:

- **`PodGroupInitiallyScheduled`** says how close the gang got: how many Pods were scheduled, how many were unschedulable, and how many were not evaluated yet.
- **`PodGroupError`** means configuration, not capacity: mismatched `schedulerName`, priority or preemption policy inside one group. No amount of waiting fixes it.
- **`SchedulingBlocked`** on a Job means the controller paused Pod creation. The Job has not failed.

What a person must not do: lower `minCount` to get a job moving. The KEP keeps the field [mutable](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md), but a gang below its real size starts a job that cannot run.

## What it costs to run

The bill is headroom. A gang of 8 needs room for 8 at once, in one rack when topology is set. A cluster that has room for 7 runs none of them, so spare capacity has to come in whole-gang sizes. The sources give no cost figure; that sizing is ours to show, not theirs.

Toil moves into configuration: gates on two components, an API group, Workload templates and upgrade checks. Risk sits in the Alpha and Beta edges:

- **Deployments**: topology is fixed for a PodGroup's life, so replacement Pods [can stay Pending](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#automatic-podgroup-management) while another rack has room.
- **Nested groups**: CompositePodGroups are placed [greedily, in a single pass without backtracking](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#designing-hierarchies-that-schedule-well).
- **Mixed groups**: for heterogeneous Pods, the KEP says a valid placement [is not guaranteed](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md).

## What gang scheduling is not

**It is not admission.** Kueue decides [whether a Job may start, by quota](/infrastructure-cloud/kueue-job-admission/). Gang scheduling decides whether its Pods fit on nodes together. The KEP says fairness and multiple workload queues stay out of kube-scheduler: ["Kueue and Volcano.sh will continue to provide this."](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md) The two stack: quota first, then nodes.

**It is not autoscaling.** Integrating cluster autoscaling with gang scheduling is a [non-goal of the KEP](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md). We infer that a gang may wait on capacity an autoscaler is still adding, and the scheduler will not ask for it.

**It is not a guarantee after start.** `minCount` binds at placement. What happens when a Pod later dies is the job controller's and the workload's concern.

## What understanding gang scheduling makes possible

You can now read a pending training job in two halves. If Kueue has not admitted it, the queue and quota explain the wait. If it is admitted and its PodGroup is `Unschedulable`, the gang does not fit yet, and the PodGroup's condition says by how many Pods.

Adopt it for jobs that cannot make progress partly placed: distributed training, MPI-style batch and tightly coupled simulations. Ignore it for Deployments of independent web replicas, where 7 of 8 running is a good day.

Watch for v1.39. The post targets [GA for the core APIs, gang scheduling and workload-aware preemption](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/#whats-next) there. When it lands, a job that needs all its workers will get them together from the stock scheduler, and stop paying for nodes it cannot use.

## Sources

- [Kubernetes v1.38: Workload-Aware Scheduling Core Is Now Beta](https://kubernetes.io/blog/2026/12/17/kubernetes-v1-38-workload-aware-scheduling/), Antoni Zawodny, Dominik Marciński, Heba Elayoty, Maciej Wyrzuc and Matt Matejczyk, Kubernetes blog, 17 December 2026.
- [Kubernetes v1.35: Introducing Workload Aware Scheduling](https://kubernetes.io/blog/2025/12/29/kubernetes-v1-35-introducing-workload-aware-scheduling/), Maciej Skoczeń and Dominik Marciński, Kubernetes blog, 29 December 2025.
- [KEP-4671: Gang Scheduling](https://github.com/kubernetes/enhancements/blob/master/keps/sig-scheduling/4671-gang-scheduling/README.md), Kubernetes enhancements, SIG Scheduling.
- [Gang scheduling](https://kubernetes.io/docs/concepts/scheduling-eviction/gang-scheduling/), Kubernetes documentation.
- [PodGroup scheduling](https://kubernetes.io/docs/concepts/scheduling-eviction/podgroup-scheduling/), Kubernetes documentation.
- [Workload API](https://kubernetes.io/docs/concepts/workloads/workload-api/), Kubernetes documentation.
- [Scheduling group](https://kubernetes.io/docs/concepts/workloads/pods/scheduling-group/), Kubernetes documentation.
- [Deployments: automatic PodGroup management](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#automatic-podgroup-management), Kubernetes documentation.
