---
# Skeleton from Lead jlpg67qo (AWS Database Blog), picked 2026-12-26.
# published and reviewed are the pick time in India (make daily may move
# them to a Gap Day); make release keeps it (ADR-0012). verified: is the
# Author's alone (ADR-0007).
title: "ElastiCache auto scaling on a custom metric: network, not CPU"
description: "Target tracking works only on a metric that falls as shards are added, which lets ElastiCache scale on the network bandwidth that large values fill."
kind: concept
vertical: databases-storage
tags: ["elasticache", "autoscaling", "valkey", "cloudwatch", "target-tracking"]
published: "2026-12-25T23:18:54+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: noor-halvorsen
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [hash-vs-range-vs-directory-sharding]
---

In a walkthrough AWS [published on 23 December 2026](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/), a load script read [100 KB values at random](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out) from a two-shard ElastiCache for Valkey cluster until each primary node was sending about 2,226 Mbps. A cache.m7g.large node has a baseline bandwidth of 0.937 Gbps. ElastiCache's predefined auto scaling metrics track CPU and memory, not bytes sent, so AWS scaled on a custom metric instead. A Lambda function [published it every minute](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#publish-a-single-value-for-the-cluster) for about $0.40 per month, a target tracking policy followed it, and the cluster grew from two shards to four in one scaling activity. This piece follows that one reading from the node down to the new shard count, and back up when the load stops.

## TL;DR

- **Target tracking on a custom metric** lets ElastiCache auto scaling hold [a CloudWatch metric you publish](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Defining-Policy-API.html#AutoScaling-Scaling-Custom-Metric) at a target value by adding or removing shards, in place of the predefined CPU and memory metrics.
- The metric must [fall as capacity rises](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking.html): double the shards and it should halve. AWS's function publishes the busiest node in each shard, averaged across shards.
- In AWS's test the loop took about 18 minutes from the first reading above target to a halved one (our arithmetic): a [3-minute alarm](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out), then resharding, which "can take 15–20 minutes under load".
- Scale-in waits longer by design: the metric must stay [below 75 percent of the target](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Criteria) for 15 minutes first.
- The cost is a pipeline to watch: if the function stops publishing, [the policy doesn't scale](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#publish-a-single-value-for-the-cluster).

## Target tracking holds one metric at a target by changing capacity

Application Auto Scaling, the service ElastiCache uses for auto scaling, defines the policy in one sentence: ["A target tracking scaling policy automatically scales your application based on a target metric value."](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking.html) You name a metric and a target value. The service [creates the CloudWatch alarms that invoke the policy](https://docs.aws.amazon.com/autoscaling/application/userguide/target-tracking-scaling-policy-overview.html#target-tracking-how-it-works) and calculates how much capacity to add or remove.

In ElastiCache, capacity is one of [two scalable dimensions](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#solution-overview): shards or replicas. A **shard** (a node group, in the API) is a primary node and its replicas. AWS's cluster, on Valkey 9.1, starts with two shards and one replica per shard. This piece scales shards.

A **predefined metric** is one ElastiCache computes for you. For shards it offers [three](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Defining-Policy-API.html#AutoScaling-Scaling-Predefined-Metric): engine CPU, memory use and database capacity use, each an average across all primary nodes. A **custom metric** is any other CloudWatch metric you name in the policy. The console [does not offer custom metrics](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling.html#AutoScaling-Managing), so you apply the policy with the CLI or API.

Auto scaling needs [cluster mode enabled, Valkey 7.2 or Redis OSS 6.0 onwards, and a Large, XLarge or 2XLarge node](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling.html#AutoScaling-Prerequisites). An alarm that only pages an engineer is not target tracking, because nothing changes capacity.

## The control loop, from node metric to shard count

```mermaid
%% title: The loop AWS tested: what crosses each arrow, and how long it takes
flowchart TD
  N["Node: NetworkBaselineUsageOutPercentage"] -->|"1 datapoint per node, every 60 s"| F["Lambda function, every 1 min"]
  F -->|"highest per shard, averaged; lags about 1 min"| M["Custom metric: 1 value per cluster"]
  M -->|"above target for 3 min"| H["High alarm"]
  M -->|"below 75 percent of target for 15 min"| L["Low alarm"]
  H -->|"add shards; 300 s cooldown"| P["Application Auto Scaling sets the shard count"]
  L -->|"remove shards; 900 s cooldown"| P
  P -->|"scale-out: 15 to 20 min under load"| R["Online resharding moves data"]
  R -->|"data sent per primary changes"| N
```

Walk it from the top, with the times (UTC) from [AWS's sample output](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out), stamped 18 November 2026. The low alarm is the return trip and has its own section below.

**Node.** ElastiCache [publishes host-level metrics for each node at 60-second intervals](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/CacheMetrics.HostLevel.html). `NetworkBaselineUsageOutPercentage` is one, and CloudWatch reports it only per node. A policy needs one series for the cluster.

**Function.** An EventBridge rule [runs a Lambda function every minute](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#publish-a-single-value-for-the-cluster). It takes the highest value in each shard, averages those across shards, and publishes the result as `BusiestNodeNetworkBaselineUsageOutPercentage`. That value lags the node metrics by about 1 minute.

**Custom metric.** It read 0.06 at 17:38, about 134 at 17:39 and about 248 at 17:40, against a target of 20.

**High alarm.** It waits for 3 consecutive minutes above the target, then invokes the policy. Application Auto Scaling [started the scale-out at 17:42:21](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-5-observe-scale-in).

**Resharding.** Data moves onto the new shards. The script first reported four shards at 17:55:02. The metric read about 115 at 17:57.

The tally, our arithmetic from those timestamps:

- 17:39 to 17:42:21: about 3 minutes for the alarm.
- 17:42:21 to 17:55:02: about 13 minutes until four shards served reads.
- 17:55:02 to 17:57: about 2 minutes until the metric showed it.

That is about 18 minutes from the first reading above target to a halved one. Every reading shown in that window is above 100, and [values above 100 percent mean the nodes use their network burst allowance](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-3-define-and-apply-the-target-tracking-policy).

## A custom metric must fall as shards are added

A custom metric works for target tracking only if it moves in inverse proportion to capacity. AWS's rule: ["Choose a metric that changes inversely proportional to a change in the capacity of your scalable target. So if you double capacity, the metric decreases by 50 percent."](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking.html) A percentage per node passes. A total for the cluster fails.

The reason is the policy's arithmetic. On a breach it adds capacity in proportion to the metric value. That is only right for what the documentation calls ["a valid utilization metric"](https://docs.aws.amazon.com/autoscaling/application/userguide/target-tracking-scaling-policy-overview.html#target-tracking-choose-metrics): one that describes how busy a scalable target is.

AWS's post applies the test to network traffic. ["A total across all primaries doesn’t meet this rule"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#solution-overview), because adding shards doesn't reduce the total. `NetworkBaselineUsageOutPercentage` does meet it: more shards spread the dataset across more primaries, so each sends less. We infer that the function's average across shards keeps that property in the one series a policy needs. The sample output shows it. Two shards sent about 2,240 Mbps per primary and four sent about 1,108 Mbps. The metric went from about 248 to about 115.

The same rule shapes AWS's other target tracking metrics. Its predefined examples are average CPU utilization and average request count per target, never a total. For a service fed by a queue, its metric math example [divides visible messages by running tasks](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking-metric-math.html#metric-math-sqs-queue-backlog) to get a backlog per task. We infer the general recipe: use a per-unit percentage, or divide a load figure by the capacity serving it.

## Large values fill the network while CPU stays low

Scale on network bandwidth when the values are large, because that is the limit such a workload reaches first. AWS's example is ["a session store that returns large serialized objects"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/), which can saturate network bandwidth while engine CPU stays low. A cluster can then reach its bandwidth limit before a CPU or memory policy reacts.

A node's bandwidth is set by its type. Among the M7g and R7g types AWS's template allows, a large node has a [baseline of 0.937 Gbps and an xlarge node 1.876 Gbps](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#walkthrough). `NetworkBaselineUsageOutPercentage` reports [outbound use as a percentage of that baseline](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/CacheMetrics.HostLevel.html). Above 100, a node of these sizes spends its burst allowance, which the documentation calls "a leading indicator that a sustained workload will eventually lead to credit exhaustion and throttling".

In the test each primary sent about 2,226 Mbps, about 2.4 times its baseline (our arithmetic), and the metric read about 248. The post reports no engine CPU figure for the run, so "CPU stays low" rests on its description, not on its output.

The target sets the headroom. AWS calls its target of 20 ["intentionally low"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-3-define-and-apply-the-target-tracking-policy). For production it advises a target as high as possible with a buffer, and "well below 100 percent". A target of 50, for example, lets traffic double before nodes reach their baseline (our arithmetic).

## Scale-out adds at least 20 percent of the shards

On scale-out, ElastiCache adds a count of shards ["equal to the larger of two numbers: Percent variation from Target and 20 percent of current shards"](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Criteria). The configured maximum caps the result. A `ScaleOutCooldown`, 300 s in AWS's policy, then spaces one scale-out from the next.

The documentation's example has 50 shards. A breach of 30 percent adds 30 percent, giving 65 shards. A breach of 10 percent still adds the 20 percent minimum, giving 60. In AWS's test the metric ran at [more than 10 times the target](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out), so one activity took the cluster from two shards to its maximum of four. It stopped there, with the metric still near 115.

The policy, field by field, from [AWS's policy file](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-3-define-and-apply-the-target-tracking-policy) and its registration command:

| Field | Value | What it is for |
| --- | --- | --- |
| `TargetValue` | 20 | The level to hold, in percent of baseline |
| `MetricName` | `BusiestNodeNetworkBaselineUsageOutPercentage` | The series the function publishes |
| `Namespace` | `Custom/ElastiCache` | Where CloudWatch files it |
| `Dimensions` | `ReplicationGroupId` = `ec-autoscale-demo` | Which cluster it describes |
| `Statistic`, `Unit` | `Average`, `Percent` | How each period is summarised |
| `ScaleOutCooldown` | 300 s | The wait after a scale-out |
| `ScaleInCooldown` | 900 s | The wait after a scale-in |
| `DisableScaleIn` | `false` | Scale-in stays on |
| Minimum, maximum capacity | 2, 4 shards | The bounds, set at registration |

During a scale-out cooldown, capacity already added counts toward the next scale-out. The intention, the documentation says, is ["to continuously (but not excessively) scale out"](https://docs.aws.amazon.com/autoscaling/application/userguide/target-tracking-scaling-policy-overview.html#target-tracking-cooldown).

## Resharding can take 15 to 20 minutes under load

AWS's figure is that resharding ["can take 15–20 minutes under load"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out). In its test, about 13 minutes passed between the start of the scale-out and the script's first report of four shards (our arithmetic). The cluster serves requests throughout.

**Resharding** is the step that makes a new shard useful: ElastiCache moves a share of the data onto it. The documentation says a cluster ["can continue to serve requests even while scaling or rebalancing is in process"](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/scaling-redis-cluster-mode-enabled.html#redis-cluster-resharding-online), with "some degradation in performance" because scaling is compute-intensive. That page gives no duration.

The new capacity counts later than the API suggests. When scaling starts, ["the status changes to modifying and the shard count updates right away, before the new shards are ready"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-4-generate-load-and-validate-scale-out). Treat the shard count as a plan until the status returns to `available`.

Two costs follow. AWS's resharding guidance is to [start during off-peak hours](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/best-practices-online-resharding.html). A reactive policy does the opposite: it reshards when the metric is highest. We infer that tension from the two pages; the scheduled action below is the post's answer to it. Clients also see the topology change. AWS's script used a cluster-aware client and [reported no failed requests while the cluster resharded](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#best-practices), and the post still advises retries with exponential backoff.

## Scale-in waits for 75 percent of the target, then 15 minutes

ElastiCache [won't scale in unless the metric is below 75 percent of the target](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Criteria). With AWS's target of 20, that line is 15. The low alarm fires after the metric stays [below 15 for 15 consecutive minutes](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#step-5-observe-scale-in), and a 15-minute cooldown separates one scale-in from the next.

This is the return trip. The load stopped after the script's 18:07:37 line. The metric read about 122 at 18:08, about 33 at 18:09 and 0.04 at 18:10. The first scale-in started at 18:25:20, 15 minutes after the metric fell below 15, and the second at 18:52:20. Each [removed one shard](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#conclusion), which returned the cluster to two.

The gap between the two directions is deliberate: 3 minutes to start adding, 15 to start removing. The service, its documentation says, ["scales out proportionally to the metric as fast as it can, but scales in more conservatively"](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Considerations). Two details make the long wait cheap. A scale-out alarm [overrides an active scale-in cooldown](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#best-practices), so new load is not kept waiting. And the post argues that the wait saves money, because ElastiCache bills each partial node-hour as a full hour.

## A silent function stops all scaling, so alarm on it

The custom metric adds a dependency that the predefined metrics do not have. If the function stops publishing, [the policy doesn't scale until data returns](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#publish-a-single-value-for-the-cluster). It does not scale in either: target tracking [does not interpret insufficient data as low utilization](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Considerations). The cluster holds its size whatever the load.

AWS's post lists [guardrails](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#best-practices):

- A missing-data alarm on the custom metric: `SampleCount` below 1 for 5 minutes, with missing data treated as breaching.
- Alarms on the function's `Errors` and `Throttles` metrics.
- For a cluster at maximum capacity: an alarm above the target, "for example 130 percent of the target for 15 minutes", routed to Amazon SNS.

The function is written to survive the scaling it causes. It reads the shard list on every run, so new shards join the average without a deploy. Metric math inside the policy could not keep up: each node metric must be listed by name, and the list goes stale when scaling adds nodes.

It takes the busiest node, not the primary, because the ElastiCache API reports node roles only for clusters with cluster mode disabled. When the application reads from replicas, the busiest node can be a replica.

## Four ways to scale, by what each tracks and costs

For large values, the custom metric tracks the resource that fills first, for about $0.40 per month in US East (N. Virginia) on top of the nodes. ElastiCache Serverless needs no policy and watches the network too. It bills reads by data transferred, so AWS says a workload reading large values ["can cost more"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#best-practices) there.

| Option | Tracks | Misses | Cost | Reaction time |
| --- | --- | --- | --- | --- |
| Predefined metric | Engine CPU or memory, averaged across primaries | Network bandwidth | Node-hours | Not published: ["a sustained period of several minutes"](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling.html#AutoScaling-Managing) |
| Custom metric | A utilization metric you publish; here, outbound bandwidth | A hot shard; everything, if the function stops | Node-hours plus about $0.40 per month | 3 min alarm; resharding can take 15 to 20 min |
| Scheduled action | The clock: capacity bounds change at set times | Load nobody predicted | Node-hours held ahead of the peak | None at the peak, if resharding has finished |
| ElastiCache Serverless | [CPU, memory and network](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Scaling-serverless.html) | Your choice of signal and node type | Data stored plus ECPUs: 1 ECPU per KB transferred | Valkey 8.0 can double supported requests per second every 2 to 3 minutes |

An **ECPU** (ElastiCache Processing Unit) is the unit Serverless bills requests in. By the post's rule, one read of a 100 KB value consumes about 100 ECPUs (our arithmetic). Node-based clusters keep data tiering, reserved node pricing, and control over node types and the scaling signal.

The options combine. A scheduled action can raise the minimum capacity shortly before an expected peak, and the target tracking policy [keeps deciding within the new bounds](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-scheduled-scaling.html).

## An average across shards does not see a hot shard

Target tracking on shards is not a fix for uneven load. Its alarms are [defined over the average across all shards](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html#AutoScaling-Scaling-Considerations), and the documentation names both ways that goes wrong: scaling when a few hot shards trigger the alarm, and not scaling because the average hides them. AWS's custom metric inherits this, since it averages the per-shard values: ["a hot shard can be overloaded while the average stays near the target"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#best-practices).

More shards do not help when the load sits on a few hot keys, as the post notes. [A hash moves a hot key, never splits it](/distributed-systems/hash-vs-range-vs-directory-sharding/). AWS's script reads keys at random, which we infer spreads its load evenly across shards. A workload with [key skew](/distributed-systems/workload-skew-in-load-tests/) may not halve so cleanly, so test with your own traffic.

It is not predictive either. The policy acts after 3 minutes above target, which is why a predictable peak belongs to a scheduled action.

## What tracking the right metric makes possible

You can now ask two questions of any cluster. Which resource reaches its limit first at peak: engine CPU, memory, or bandwidth as a percentage of baseline? And does the metric for it halve when the shards double? With both answered, the policy is the nine rows above and one function.

The loop's delays become numbers to plan around. About 3 minutes for the alarm and 15 to 20 for resharding tell you how much headroom the target must leave, and which peaks need a scheduled action instead.

To try it, AWS's [sample repository](https://github.com/aws-samples/sample-Elasticache-custom-metric-auto-scaling), under the MIT-0 licence, deploys the cluster, the function and the load script. The post puts the walkthrough at [about 2 hours and approximately $10 in US East (N. Virginia)](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/#prerequisites). What the design makes cheap is the signal: one number a minute, for about $0.40 a month, that says how full the busiest node in each shard is. With it, a cluster serving 100 KB values can run two shards on a quiet day and four at the peak.

## Sources

- Rajan Timalsina, ["Auto scale Amazon ElastiCache for Valkey and Redis OSS on custom metrics"](https://aws.amazon.com/blogs/database/auto-scale-amazon-elasticache-for-valkey-and-redis-oss-on-custom-metrics/), AWS Database Blog, 23 December 2026.
- AWS, Application Auto Scaling User Guide: [target tracking scaling policies](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking.html), [how target tracking scaling works](https://docs.aws.amazon.com/autoscaling/application/userguide/target-tracking-scaling-policy-overview.html), [target tracking with metric math](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-target-tracking-metric-math.html), [scheduled scaling](https://docs.aws.amazon.com/autoscaling/application/userguide/application-auto-scaling-scheduled-scaling.html).
- AWS, Amazon ElastiCache User Guide: [Auto Scaling](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling.html), [target tracking scaling policies](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Policies-Target.html), [defining a scaling policy](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/AutoScaling-Scaling-Defining-Policy-API.html), [host-level metrics](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/CacheMetrics.HostLevel.html), [scaling clusters with cluster mode enabled](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/scaling-redis-cluster-mode-enabled.html), [online cluster resizing](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/best-practices-online-resharding.html), [scaling ElastiCache Serverless](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Scaling-serverless.html).
- AWS Samples, [sample-Elasticache-custom-metric-auto-scaling](https://github.com/aws-samples/sample-Elasticache-custom-metric-auto-scaling), MIT-0 licence.
