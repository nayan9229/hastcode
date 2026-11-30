---
# Skeleton from Lead t47cfsy7 (Fly.io Infra Log), picked 2026-11-30.
# Follow docs/editorial/case-study-writing-guide.md; no author notes are
# left. published and reviewed are the pick time (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Fly.io image pulls: how full root disks blocked deploys in IAD"
description: "How Fly.io stores images on each host's root disk, and why a 90% placement cutoff below a 95% cleanup closed about 110 hosts with no demand spike."
kind: case-study
vertical: infrastructure-cloud
tags: ["container-images", "capacity-planning", "scheduling", "incident-review", "fly-io"]
published: "2026-11-30T17:07:48Z"
verified: 2026-11-30
reviewed: "2026-11-30T17:37:35Z"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

On 30 October, Fly.io's placement logic had [closed about 110 of the roughly 290 hosts in its IAD region to new Machines](https://fly.io/infra-log/slow-image-pulls-iad/), and demand had not spiked. Each closed host's root disk, where Fly.io keeps container images, had passed 90% full, and nothing cleaned images up before 95%. This is how an image reaches a Fly.io host, why those two thresholds closed the hosts together, and what each fix costs.

## TL;DR

- A Fly Machine is [a VM](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/) that Fly.io [builds from a container image](https://fly.io/blog/docker-without-docker/). To run one, a host pulls the image from a regional registry and [keeps it on its own root filesystem](https://fly.io/infra-log/slow-image-pulls-iad/).
- Two thresholds were in the wrong order: placement [stops scheduling onto a host past 90% full, and on the affected hosts nothing cleaned images up before 95%](https://fly.io/infra-log/slow-image-pulls-iad/). A full host closed and stayed closed.
- A cleanup the day before had levelled the affected hosts, so they [refilled at roughly 2.4 GB per hour each](https://fly.io/infra-log/slow-image-pulls-iad/) and crossed 90% together. At the same time the registry's eight workers saturated their network, and pulls slowed from about 35 seconds to three to five minutes on some hosts.
- Fly.io turned on TCP offloading at the registry and restarted `flyd` to clean images up. It calls the restart ["not a permanent fix"](https://fly.io/infra-log/slow-image-pulls-iad/), and the faster registry now fills hosts faster.

## The path an image takes, and the two thresholds on the disk

The diagram is ours, redrawn from the text of Fly.io's Infra Log entry, which has no figure; [the original is here](https://fly.io/infra-log/slow-image-pulls-iad/). Read it top to bottom. A request to create or update a Machine goes to placement, which picks a host. The host pulls the image from the regional registry, the service that stores images, and keeps it on its root filesystem. Two thresholds watch that filesystem: one closes the host, the other cleans it. Steps 1 to 4 below walk those parts in that order.

```mermaid
%% title: How an image reaches a Fly.io host, and the two thresholds on its root disk (redrawn from Fly.io's description)
flowchart TD
  Create["Machine create or update in IAD"] --> Place{"Placement logic: a host whose root filesystem is under 90% full"}
  Place -->|"no eligible host"| NoCap["Create fails with no_capacity"]
  Place -->|"host chosen"| Host["Host (worker), with flyd orchestrating its Machines"]
  Reg["Regional registry: eight workers"] -->|"image pull, normally about 35 seconds"| Host
  Host --> Disk[("Root filesystem: images for this host's Machines")]
  Disk -->|"passes 90% full"| Closed["Host closed to new Machines"]
  Disk -->|"hits 95%, or flyd restarts"| Clean["Image cleanup"]
  Clean -->|"frees space"| Disk
  Closed -.->|"skipped"| Place
```

The entry does not say in which order placement and the pull happen. We infer placement comes first: an older Fly.io post says that creating a Machine [reserves space on a worker](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/), and the image has to land on that worker.

Two more edges are our inference. The entry reports `no_capacity` and placement finding no eligible host, and does not link them. It says nothing cleaned images up before 95%, not that a cleanup runs there; its plan to reclaim earlier implies one does.

## Deploys slowed and creates failed while demand stayed normal

Customers saw two symptoms in IAD. [New or updated Machines took minutes to start instead of seconds, and some deploys timed out](https://fly.io/infra-log/slow-image-pulls-iad/). A growing share of Machine creates failed outright with `no_capacity`. Machines that were already running were fine.

Fly.io [traces both symptoms to one cause](https://fly.io/infra-log/slow-image-pulls-iad/): "a lot of image pulls". It names two problems, the registry and the disks. We infer the slow starts came from the first and the failed creates from the second. Over about 12 hours, the number of IAD hosts closed for full disks rose from 46 to roughly 110, out of about 290.

The closed hosts were costly ones to lose. They [held most of the region's free memory](https://fly.io/infra-log/slow-image-pulls-iad/), so IAD had spare capacity that placement could not use. In the worst hour, 17% of placement attempts found no eligible host. A batch of other hosts was already out, drained for a week of datacenter power maintenance.

The line that stands out is about load: ["Demand hadn't spiked; this is just what normal looks like now."](https://fly.io/infra-log/slow-image-pulls-iad/) The entry names no traffic surge, bad deploy or hardware fault. The region ran short of hosts on an ordinary day. In our reading, that makes this a design problem, not an accident.

## Cache whole images on the host, or stop copying them

Fly.io copies each image to the host that runs it, and its older posts explain why. [Pulling containers from registries](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/) was the costliest step in starting a Machine. So each server kept a local image cache, and after the first deployment on a server, ["subsequent deployments are lightning fast"](https://fly.io/blog/docker-without-docker/).

Three options appear in the entry:

- **More room.** During the incident Fly.io [brought five new hosts online and raised a CPU limit](https://fly.io/infra-log/slow-image-pulls-iad/). That adds room and leaves both thresholds where they were.
- **The same cache, cleaned sooner.** In the short term Fly.io is [looking at cleaning images up earlier, "closer to 80% than 95%"](https://fly.io/infra-log/slow-image-pulls-iad/), and at clearing images for Machines stopped for a long time.
- **No whole-image copy.** In the long term it wants to stop copying whole images onto hosts. An [early prototype](https://fly.io/infra-log/slow-image-pulls-iad/) serves a Machine's root filesystem directly from the image's layers.

The deciding argument, as we read it, is the workload. A cache pays when the same image is wanted twice. Some platforms on Fly.io now [create a separate app, with its own image, for every end user, project or session](https://fly.io/infra-log/slow-image-pulls-iad/). Fly.io says that means "a steady stream of first-time image pulls". We infer that such a cache fills with images few later Machines will ask for.

## Step 1: placement picks a host, and skips any past 90% full

`flyd` is, in the entry's words, ["our orchestrator for Fly Machines"](https://fly.io/infra-log/slow-image-pulls-iad/). An older Fly.io post calls it [the source of truth for all the VMs running on one worker](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/). A worker is a host, the word we use throughout. In that post, a service called `flaps` collects capacity information from every `flyd` in the region. It then runs "a quick best-fit ranking over the workers with space".

The entry adds one rule. Fly.io's placement logic [stops scheduling new Machines onto a host once its root filesystem passes 90% full](https://fly.io/infra-log/slow-image-pulls-iad/). The entry does not say which component applies the rule. A host over the line is closed: its running Machines carry on, and it takes no new ones.

We infer the rule protects those running Machines from a host whose disk fills completely. Its cost is that disk, not memory or CPU, can decide how much of a region is usable.

The older post also suggests why a full region fails instead of overflowing. A request for one region gets Machines in that region or, in Fly.io's words, is ["going to get nothing"](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/). We infer that is why customers saw `no_capacity` and not Machines landing in another region.

## Step 2: the host pulls the image from eight registry workers

Fly.io [hosts its own Docker registry](https://fly.io/blog/docker-without-docker/), a custom repository server that users push images to. [Each app gets its own registry path](https://docs.fly.io/blueprints/using-the-fly-docker-registry). A host that needs an image pulls it from the registry in its region, and in IAD that registry [ran on eight workers](https://fly.io/infra-log/slow-image-pulls-iad/). The entry calls them registry workers; we keep "host" for the servers that run Machines.

On 30 October those workers [saturated their network throughput](https://fly.io/infra-log/slow-image-pulls-iad/). Pulls that normally finish in about 35 seconds took three to five minutes on some hosts. We infer that is the slow-start symptom: a new Machine waits for its image.

One registry worker had handled traffic spikes better than the rest. It was [the only one with TCP offloading enabled](https://fly.io/infra-log/slow-image-pulls-iad/). Fly.io rolled offloading out to all eight behind a feature flag, and the registry's p99 response time recovered. The p99 is [the time that 99% of responses come in at or under](/distributed-systems/hdr-histograms-tail-latency/).

The entry does not say which offload it means. Linux's TCP segmentation offload lets a network device [split one large frame into many](https://docs.kernel.org/networking/segmentation-offloads.html#tcp-segmentation-offload). We infer that is the kind at work here: the kernel handles fewer, larger frames, so each registry worker spends less CPU per byte sent.

## Step 3: the image stays on the host's root filesystem

Every host [keeps the images for its Machines on its root filesystem](https://fly.io/infra-log/slow-image-pulls-iad/), the filesystem the host's own operating system lives on. An older Fly.io post had each server run [containerd as an image cache, on an LVM2 thin pool of block devices](https://fly.io/blog/docker-without-docker/). The entry says its prototype avoids building each image into ["a single blob on the host"](https://fly.io/infra-log/slow-image-pulls-iad/), so we infer hosts build that blob today. The Sources do not say how the two relate, so we take the entry as current.

The affected hosts had two disadvantages. Their root disks are [around 440 GB, about half the 895 GB of other IAD hosts](https://fly.io/infra-log/slow-image-pulls-iad/). And the group was pulling 27,000 to 40,000 images every 12 hours, around 7.5 to 11 TB of compressed layers.

Divide the bytes by the count at either end of the range, and the average image is roughly 275 MB compressed (our arithmetic, not Fly.io's). The average image is small. The count is what fills the disk.

Disk size matters in proportion. Each affected host [refilled at roughly 2.4 GB per hour](https://fly.io/infra-log/slow-image-pulls-iad/). That is about 0.55% of a 440 GB disk per hour. The same rate would be about 0.27% of an 895 GB disk (both figures are our arithmetic). A percentage threshold arrives twice as fast on the smaller disk.

## Step 4: cleanup waited for 95%, so a closed host stayed closed

This is the fault. On the affected hosts, [nothing cleaned images up before the disk hit 95%](https://fly.io/infra-log/slow-image-pulls-iad/), and placement had already closed the host at 90%.

Work it through on a 440 GB disk (our arithmetic). The host closes at 396 GB. Cleanup starts, we infer, at 418 GB. Between them lie 22 GB, about nine hours at 2.4 GB per hour. For those hours the host is closed and nothing frees space.

It may be worse than nine hours. A closed host takes no new Machines, so we infer it pulls fewer new images and fills more slowly. If so, it reaches 95% late or never, and the cleanup that would reopen it does not run. The entry does not say whether any closed host reached 95%.

Timing turned one closed host into many. [A cleanup the day before](https://fly.io/infra-log/slow-image-pulls-iad/) had reset all of these hosts to the same level at the same moment. They refilled at about the same rate, so they crossed 90% together. A shared starting level and a shared rate make a shared deadline.

One host closing is routine: the ranking picks another. Dozens closing in the same 12 hours leave it far fewer to pick from.

## The way out was a restart that runs the cleanup

Fly.io [took three actions to get capacity back](https://fly.io/infra-log/slow-image-pulls-iad/). First it temporarily raised the CPU overcommit limit used by placement from 2.0 to 2.5, which reopened about 14 hosts. We infer those hosts had been closed by the CPU limit, not by their disks.

Then it restarted `flyd` across IAD. The restart itself was not the point. Starting `flyd` [kicks off an image reclaim](https://fly.io/infra-log/slow-image-pulls-iad/), Fly.io's word for the cleanup, so restarting it everywhere forced the cleanup that 95% had not triggered.

Within about ten minutes, [hosts closed for disk pressure fell from about 110 to 1](https://fly.io/infra-log/slow-image-pulls-iad/). Placement rejections fell from around 20,000 a minute to around 1,000, and failed reservations went to zero.

Fly.io also brought five new hosts online. Deploys were succeeding again [about an hour and forty-five minutes](https://fly.io/infra-log/slow-image-pulls-iad/) after it started working the incident.

The cleanup on startup gave Fly.io a second way to run cleanup, one that did not wait for the 95% line. That second path is why hosts reopened within minutes of the restart.

## What the fixes cost

Fly.io is plain about the limits. ["The disk remedy is a restart, not a permanent fix"](https://fly.io/infra-log/slow-image-pulls-iad/), and nothing stops the hosts refilling on the same schedule. It restarted `flyd` again a few hours later to gain more time. It also built a dashboard to watch root disk usage on these hosts.

The registry fix has a cost Fly.io names itself. Now that the registry serves images much faster, [hosts fill up faster](https://fly.io/infra-log/slow-image-pulls-iad/). We infer the slow registry had been holding the fill rate down. Speed up one stage of a pipeline and the pressure moves to the next.

The CPU change has a cost the entry does not discuss. We infer a limit of 2.5 lets placement promise more virtual CPU per physical CPU than 2.0 did, so busy Machines contend more. The entry calls the raise temporary and does not say whether it has been reversed.

Cleaning up near 80% gives up cache. On a 440 GB disk, cleanup would start at 352 GB of images instead of 418 GB (our arithmetic). We infer more images are removed and pulled again, which sends load back to the registry. Clearing images for long-stopped Machines costs the same way: we infer the next start of such a Machine waits for a pull.

The long-term design carries the largest unknown. Fly.io calls it ["an early prototype"](https://fly.io/infra-log/slow-image-pulls-iad/).

## The evidence: ten minutes to reopen, and what the entry leaves out

The recovery numbers are the evidence. [About 110 closed hosts fell to 1 in about ten minutes](https://fly.io/infra-log/slow-image-pulls-iad/), and rejections fell about twentyfold (our arithmetic). They show that the cleanup frees enough space to reopen a host.

For the registry, the evidence is thinner. Its p99 response times "recovered", with no figure, and Fly.io says only that the fix ["should hold"](https://fly.io/infra-log/slow-image-pulls-iad/).

The gaps matter to anyone applying the lesson:

- The entry does not say how many hosts were in the affected group. So the group's 7.5 to 11 TB per 12 hours cannot be checked against 2.4 GB per hour per host.
- It does not say what the cleanup removes, or what the previous day's cleanup was.
- It gives the size of compressed layers, not the size an image takes on the host's disk.
- It gives no count of failed deploys or affected customers.
- It gives no start time for the prototype to compare with a cached image.

The entry is a short incident note, not a design paper. It gives thresholds and rates, and leaves the reader to connect them.

## What serving images on demand would make possible

The prototype [serves Machine root filesystems directly from OCI layers using nydus and EROFS](https://fly.io/infra-log/slow-image-pulls-iad/). An OCI layer is [a filesystem, or a set of changes to one, packed into a blob](https://github.com/opencontainers/image-spec/blob/main/layer.md). EROFS is, in the kernel's documentation, ["a modern, efficient, and secure read-only kernel filesystem"](https://docs.kernel.org/filesystems/erofs.html#overview), designed for uses that include container images. Nydus calls itself ["an EROFS-native container image format and runtime"](https://github.com/dragonflyoss/nydus). Its images are [downloaded on demand, in chunks](https://nydus.dev/).

If that holds for Machines, we infer a host stores the chunks its Machines read, not every layer of every image. The cost moves. We infer first reads then wait on the network, the trade our [snapshot restore comparison](/databases-storage/snapshot-restore-hydration/) measures for database volumes. Netflix names [lazy-pulling snapshotters](/infrastructure-cloud/netflix-single-tenant-titus/) among the ways to cut container launch time. Nydus's own tooling [converts an OCI image into a Nydus image](https://nydus.dev/), and the entry does not say whether the prototype converts.

Three checks follow for your own fleet:

- **Order your thresholds.** Cleanup must fire below the limit that takes a node out of service. Check both numbers for every resource.
- **Break up synchronised resets.** After a fleet-wide cleanup, every node starts at the same level. Stagger the cleanup so they do not all fill on the same day.
- **Measure hours to threshold, not percent full.** Headroom divided by fill rate tells you when a node closes. Small disks get there first.

What could go right is a region whose capacity is set by memory and CPU again, not by disk.

## Sources

- [Slow image pulls and full root disks block deploys in IAD](https://fly.io/infra-log/slow-image-pulls-iad/), Fly.io Infra Log, entry dated October 30
- [Carving The Scheduler Out Of Our Orchestrator](https://fly.io/blog/carving-the-scheduler-out-of-our-orchestrator/), Fly.io blog
- [Docker without Docker](https://fly.io/blog/docker-without-docker/), Fly.io blog
- [Managing Docker Images with Fly.io's Private Registry](https://docs.fly.io/blueprints/using-the-fly-docker-registry), Fly.io docs
- [Linux kernel documentation: Segmentation Offloads, TCP Segmentation Offload](https://docs.kernel.org/networking/segmentation-offloads.html#tcp-segmentation-offload)
- [Linux kernel documentation: EROFS, Enhanced Read-Only File System](https://docs.kernel.org/filesystems/erofs.html#overview)
- [OCI Image Format Specification: Image Layer Filesystem Changeset](https://github.com/opencontainers/image-spec/blob/main/layer.md)
- [Nydus](https://nydus.dev/)
- [Nydus README](https://github.com/dragonflyoss/nydus), dragonflyoss/nydus on GitHub
