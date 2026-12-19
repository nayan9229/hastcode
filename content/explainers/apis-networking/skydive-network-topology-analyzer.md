---
# Skeleton from Lead xajzj4p3 (skydive.network), picked 2026-12-15.
# Written to docs/editorial/case-study-writing-guide.md. published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Skydive network topology analyzer: how agents build one graph"
description: "Skydive turns each host's links, bridges and flows into one Gremlin-queryable graph with full history, at the price of etcd and Elasticsearch."
kind: case-study
vertical: apis-networking
tags: ["network-observability", "topology", "flow-capture", "gremlin", "skydive"]
published: "2026-12-11T23:26:25+05:30"
verified: 2026-12-19
reviewed: "2026-12-19T22:18:54+05:30"
author: callum-rook
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: system-name.png
# hero_alt: "What the image shows"
related: [cilium]
---

A Skydive capture names no interface. It holds a Gremlin expression that is evaluated continuously, so it can [target nodes that do not exist yet](https://skydive.network/documentation/cli#flow-capture). That works because Skydive, an [open source real-time network topology and protocols analyzer](https://skydive.network/documentation), keeps a live graph of the network. An agent on each host turns netlink, OVSDB, Docker, NetNS and LLDP events into nodes and edges, and fills a flow table from packet captures. Analyzers gather the agents' graphs, tag each flow with where it was captured, where it came from and where it went, and [keep every change in a datastore](https://skydive.network/documentation#architecture). We follow one host's events into that graph, hop by hop, and count what crosses each hop and what it costs to run.

## TL;DR

- Skydive is an [open source real-time network topology and protocols analyzer](https://skydive.network/documentation). Agents on each host build a graph of interfaces, bridges, namespaces and containers; analyzers hold the combined graph and its history.
- It exists because a network's path crosses many hosts and layers, and the project [aims to provide "a comprehensive way of understanding"](https://skydive.network/documentation) what happens across all of them.
- [Topology probes fill each agent's in-memory graph, and flow probes fill its flow table](https://skydive.network/documentation#architecture). Both reach the analyzer, the graph over WebSocket and flows over WebSocket or UDP. The analyzer enhances flows and writes to Elasticsearch, and captures wait in etcd for matching nodes.
- The price is a stack to run: agents, analyzers, etcd and Elasticsearch. The project is also quiet: [v0.28.0, from August 2021, is the latest release](https://github.com/skydive-project/skydive/releases/tag/v0.28.0), and the [newest commit on master is from July 2024](https://github.com/skydive-project/skydive/commit/a4452f21475423ba507db191901357fec8ac98fe).

## One host's events, hop by hop, into the global graph

The diagram is ours, redrawn from the text of [the Architecture section of Skydive's documentation](https://skydive.network/documentation#architecture) and the project's code. Read it top to bottom. Hops 1 to 3 build and store the topology. Hops 4 to 6 place a capture. Hops 7 to 9 carry flows. Hops 10 and 11 read the result.

```mermaid
%% title: How Skydive turns one host's events into a queryable graph (redrawn from Skydive's documentation)
sequenceDiagram
  participant H as Host (kernel, OVS, Docker)
  participant A as Agent (in-memory graph, flow table)
  participant E as etcd (API objects)
  participant Z as Analyzer (global graph, API and UI on 8082)
  participant S as Elasticsearch (history)
  participant R as Reader (Gremlin, API, web UI)
  H->>A: 1. netlink, OVSDB, Docker, NetNS and LLDP events
  A->>Z: 2. graph notifications over WebSocket /ws/agent/topology
  Z->>S: 3. every graph modification
  R->>Z: 4. POST /api/capture with a Gremlin expression
  Z->>E: 5. capture stored as an API object
  E-->>A: 6. agents watch etcd
  Note over A: On-demand probe starts on every matching node, now or later
  H->>A: 7. packets via AFPacket, PCAP, eBPF, sFlow, DPDK or OVS mirroring
  A->>Z: 8. flows on update or expiry, WebSocket /ws/agent/flow or UDP
  Note over Z: Flow enhancer adds capture point, origin and destination
  Z->>S: 9. enhanced flows
  R->>Z: 10. Gremlin query
  alt the past, with At
    Z->>S: 11. read the history
  else live
    Z->>A: 11. ask the agents
  end
```

This ledger lists what crosses each hop. The ports are the ones in the documentation's own examples, not fixed defaults.

| Hop | What crosses | How | Port in the docs' examples |
|---|---|---|---|
| 1 | Link, bridge, namespace and container events | [Agent topology probes](https://skydive.network/documentation#topology-probes-supported) | OVSDB on [6640](https://skydive.network/documentation/getting-started#openstackdevstack) |
| 2 | Graph notifications | [WebSocket](https://github.com/skydive-project/skydive/blob/master/agent/agent.go#L176), `/ws/agent/topology` | Analyzer on [8082](https://github.com/skydive-project/skydive) |
| 3, 9 | Graph changes, then flows | [Storage backend](https://skydive.network/documentation/getting-started#history-and-datastore) | Elasticsearch on [9200](https://skydive.network/documentation/getting-started#history-and-datastore) |
| 4 to 6 | A capture and its Gremlin expression | [`POST /api/capture`](https://skydive.network/documentation/api#capture), then [etcd](https://skydive.network/documentation#architecture) | etcd on [12379](https://skydive.network/documentation/deployment) |
| 7 | Packets | [Flow probes](https://skydive.network/documentation#flow-probes-supported) | sFlow target on [6343](https://skydive.network/documentation/cli#flow-capture) |
| 8 | Flows | [WebSocket or UDP](https://github.com/skydive-project/skydive/blob/master/flow/client/flow_client.go) | Analyzer on 8082 |
| 10, 11 | A Gremlin query and its result | [`POST /api/topology`](https://skydive.network/documentation/api#topologyflow-request) | Analyzer on 8082 |

## Why one host's view of the network falls short

Take a host that runs containers or virtual machines. One packet can cross a veth pair, a Linux bridge or an OVS bridge, a network namespace and a physical NIC before it leaves. Skydive's [capture types](https://skydive.network/documentation/cli#flow-capture) name exactly these: OVS bridges, Linux bridges, veth pairs and DPDK-managed interfaces. Then the next host repeats the path.

A capture on one interface sees one of those hops. We infer the pain Skydive targets from that: answering "where did this flow go?" means knowing how every interface connects, on every host, at the moment the flow ran. The project states its aim as giving ["a comprehensive way of understanding what is happening in the network infrastructure"](https://skydive.network/documentation).

Its answer is a data model, not a tool per layer. Everything becomes a node or an edge in one graph, and every flow is tied to the nodes it touched. The documentation does not describe an earlier design or the alternatives the project turned down. The sections below walk the diagram.

## Step 1: topology probes turn host state into nodes and edges

Topology probes fill the graph. Agent probes read the host they run on, and the documentation lists [Docker, Ethtool, LibVirt, LLDP, Lxd, NetLINK, NetNS, Neutron, OVSDB, Opencontrail, runC, Socket Information and VPP](https://skydive.network/documentation#topology-probes-supported). Kubernetes (`k8s`), Istio and OVN are analyzer probes instead: probes that [extract topology "from a remote global entity"](https://skydive.network/documentation#topology-probes-supported).

That split follows where the truth lives. A veth pair exists in one host's kernel, so an agent there sees it. A Kubernetes pod is defined in the cluster's API server, so the analyzer reads it once for the whole cluster. We infer this reasoning from the list; the documentation does not state it.

The agent's graph lives in memory. Skydive's graph engine is [event based: each modification sends a notification](https://skydive.network/documentation#architecture), and agents always use the `memory` backend. When a container starts, we infer, the netlink probe sees its new link, the NetNS probe sees its namespace, and the Docker probe sees the container. Each adds or changes a node, and each change is one notification.

The documentation names [namespaces, netlink and OVSDB](https://skydive.network/documentation#architecture) as examples of what probes collect. It does not list the node types or edge types each probe writes.

## Step 2: flow probes capture packets into the agent's flow table

Flow probes [capture packets and fill the agent's flow tables](https://skydive.network/documentation#architecture). Each capture type fits a kind of interface, [per the CLI documentation](https://skydive.network/documentation/cli#flow-capture):

- `afpacket` and `pcap`: Linux bridges, veth pairs and other kernel devices.
- `eBPF`: flow capture inside the kernel.
- `ovssflow`, `ovsnetflow` and `ovsmirror`: interfaces OVS manages; `ovsmirror` uses OVS port mirroring.
- `sFlow`: a socket that reads sFlow frames.
- `dpdk`: interfaces DPDK manages.
- `pcapsocket`: a TCP socket that [injects traffic from a PCAP file](https://skydive.network/documentation/cli#pcap-files).

The flow table [tracks packets and keeps per-flow metrics](https://skydive.network/documentation#architecture). Flows leave it ["at a given frequency or when the flow expires"](https://skydive.network/documentation#architecture). In the agent's code those are the [`flow.update` and `flow.expire` settings](https://github.com/skydive-project/skydive/blob/master/agent/agent.go#L195-L196). The documentation points to the config file and gives no default values for either.

The choice likely matters for cost. We infer that from how each technique works, not from the documentation. AFPacket and PCAP copy packets to user space, eBPF can summarise them in the kernel, and sFlow samples them. The documentation publishes no overhead numbers for any capture type.

## Step 3: the analyzer holds the global graph and enhances every flow

An agent sees one host and keeps its graph in memory. An analyzer [receives every agent's flows, runs the cluster-wide probes, enhances flows and passes them to the datastore](https://skydive.network/documentation#architecture), and serves the [web UI](https://github.com/skydive-project/skydive). The project's README says agents forward topology and flows ["to a central agent for further analysis"](https://github.com/skydive-project/skydive). We infer that "central agent" means the analyzer: a separate process with its own role, not one more host agent.

The code shows the link. The agent reads its list of analyzers from configuration and opens a [pod connection to `/ws/agent/topology`](https://github.com/skydive-project/skydive/blob/master/agent/agent.go#L176). The analyzer runs a [hub on the same path](https://github.com/skydive-project/skydive/blob/master/analyzer/server.go). We infer that the hub applies each agent's notifications to the analyzer's own graph, making one global graph. The documentation says only that [graphs expose notifications over WebSocket](https://skydive.network/documentation#architecture).

Flows travel separately. The agent's flow client uses [WebSocket on `/ws/agent/flow` or UDP](https://github.com/skydive-project/skydive/blob/master/flow/client/flow_client.go), chosen by `flow.protocol`. A [code comment](https://github.com/skydive-project/skydive/blob/master/flow/client/flow_client.go) sets the batch to one flow for UDP "to ensure that the flow can be sent even with rawpackets", and larger for WebSocket.

Then the flow enhancer runs. Each new flow is enhanced with [where it was captured, where it originates and where it is going](https://skydive.network/documentation#architecture). The Gremlin documentation lists [`NodeTID`, `ANodeTID` and `BNodeTID`](https://skydive.network/documentation/api-gremlin) among a flow's fields. We infer that they hold the capture node and the two endpoint nodes. Only `NodeTID` appears in [the flow schema](https://github.com/skydive-project/skydive/blob/master/flow/flow.proto), so the two sources disagree.

## Step 4: captures wait in etcd for interfaces that appear later

A capture is an API object stored in etcd, holding a Gremlin expression. Agents watch etcd, and each agent's on-demand probe starts capturing on every graph node that matches, including nodes created after the capture. The documentation says Skydive [uses etcd "to store API objects like captures"](https://skydive.network/documentation#architecture), and that agents watch it ["so that they can react on API calls"](https://skydive.network/documentation#architecture).

The on-demand probe [watches etcd and the graph](https://skydive.network/documentation#architecture). When a capture is created, it looks for graph nodes matching the expression and starts capturing on each. The CLI documentation adds the property that matters: the expression is [continuously evaluated, so a capture can be defined on nodes that do not exist yet](https://skydive.network/documentation/cli#flow-capture). Its use case is a capture ["on all OpenvSwitch whatever the number of Skydive agents you will start"](https://skydive.network/documentation/cli#flow-capture).

A capture is created with [`POST /api/capture`](https://skydive.network/documentation/api#capture) or the CLI's [`capture create`, which takes `--gremlin` and `--type`](https://skydive.network/documentation/cli#flow-capture). Here is an expression of ours, in the documented syntax, that matches every OVS bridge:

```text
G.V().Has('Type', 'ovsbridge')
```

Picture it on a busy cluster (our example). A new hypervisor joins with two OVS bridges. Its agent reports both bridges as nodes, and the agent's on-demand probe finds that they match the stored expression. Capture starts with no second API call. We infer that the analyzer writes the capture to etcd in hop 5, since the API it serves is where captures are created.

## Step 5: every change goes to Elasticsearch, so the past stays queryable

The analyzer writes every topology modification and every flow to a datastore, so the graph keeps its full history. The documentation says [each modification is kept "so that we have a full history of the graph"](https://skydive.network/documentation#architecture). Skydive [supports two backends, Elasticsearch and OrientDB](https://skydive.network/documentation/getting-started#history-and-datastore).

Configuration names a storage entry and points both streams at it. The documented example defines `storage.myelasticsearch` with `driver: elasticsearch` and `host: 127.0.0.1:9200`, then sets [`topology.backend` and `flow.backend` to it](https://skydive.network/documentation/getting-started#history-and-datastore). Release v0.27.0 [moved to Elasticsearch v7](https://github.com/skydive-project/skydive/releases/tag/v0.27.0) in December 2020.

History is what makes a deleted interface debuggable. Say a container crashed at 10:02 and its veth pair went with it; the times are ours. A live query finds nothing, because the node is gone. A query at 10:01 finds the veth, the bridge it hung from and the flows captured on it. Netlink reported the deletion as one more modification, so the earlier state is still in the store.

## Step 6: Gremlin reads the past from the datastore and the present from agents

Skydive queries its graph with [a subset of the Gremlin language](https://skydive.network/documentation/api-gremlin). A query starts at `G`, steps through vertices with `V()`, filters with `Has()`, follows edges with `Out()` and turns to flows with `Flows()`. Adding `At()` asks about the past. The [Gremlin engine reads the datastore for the past and the agents for live troubleshooting](https://skydive.network/documentation#architecture).

These three expressions are ours, written in the syntax the [Gremlin documentation](https://skydive.network/documentation/api-gremlin) describes:

```text
G.V().Has('Name', 'br-int').Out()
G.V().Has('Name', 'br-int').Flows()
G.At('-5m').V()
```

The first finds the nodes one edge out from `br-int`; the documentation's own example uses this step to return the OpenvSwitch ports of a bridge. The second returns the node's flows. The third returns the whole graph as it was five minutes ago. [`At()` takes a timestamp, an RFC 1123 date or a Go duration](https://skydive.network/documentation/api-gremlin).

Every reader uses the same language. The REST API takes it as [`{"GremlinQuery":"G.V()"}` in a `POST /api/topology`](https://skydive.network/documentation/api#topologyflow-request). The CLI wraps it in [`skydive client query`](https://skydive.network/documentation/cli#topology-requests). The web UI is served by the analyzer, on [port 8082 in the README's example](https://github.com/skydive-project/skydive). The deleted veth from Step 5 is one `At()` away: give it 10:01, a minute before the crash.

## What it costs to run

Skydive is a stack, not a binary. You run an agent on every host, one or more analyzers, an etcd for captures and an Elasticsearch or OrientDB for history. Each is one more service to size, secure and upgrade.

The agents sit close to the kernel. Netlink, NetNS and packet capture need access to the host's network stack. We infer that agents need elevated privileges on every host, which widens what a compromised agent can see.

History grows with change. Every topology modification and every flow is written to the datastore. The documentation we read gives no retention setting or storage estimate, so a busy cluster's growth is yours to measure.

The project is quiet. The [latest release, v0.28.0, is from 17 August 2021](https://github.com/skydive-project/skydive/releases/tag/v0.28.0), and added a second version of the web UI. The repository is [not archived and is Apache 2.0 licensed](https://github.com/skydive-project/skydive), and its [newest commit, from 17 July 2024](https://github.com/skydive-project/skydive/commit/a4452f21475423ba507db191901357fec8ac98fe), updated two OpenShift templates. If you adopt it, plan to own fixes yourself.

The documentation has drifted from the code. Its pages carry a 2017 copyright, and the flow fields it lists differ from the flow schema, as Step 3 showed.

## What the documentation does not measure

The documentation explains the design and how to use it. It publishes no benchmarks: no CPU or memory cost per agent, no overhead per capture type, no largest tested cluster and no query latencies. It names no rejected designs, so we cannot say why the project chose a graph engine with WebSocket notifications over, say, polling each host.

What it does show is a consistent model. Topology, flows, captures and history all go through one graph and one query language. Every behaviour in this piece is documented in the project's pages or visible in its code, and each inference is marked as ours.

## What a queryable network graph makes possible

The design's lasting idea is that the network is data with a history. Once every interface, bridge and flow is a node or an edge with timestamps, "what was connected to what when this flow ran" becomes a query. A deleted container is still debuggable.

The second idea travels further: a capture is a standing query, not an instruction. You state which kind of node you want watched, and every agent applies it to nodes that exist now and nodes that appear later. Any system that must act on resources that come and go can borrow it.

If you run OVS, OpenStack or containers on hosts you control, you can try it. Start an agent and an analyzer, open the web UI on 8082, and run `G.V()`. Before depending on it, weigh the quiet release history. On Kubernetes with an eBPF dataplane, [Cilium's Hubble](/apis-networking/cilium/) offers live flow visibility from a project with current releases. Either way, ask your own tooling Skydive's question: can it tell you what an interface was connected to an hour after it was deleted?

## Sources

- [Skydive documentation: overview and Architecture](https://skydive.network/documentation), Skydive project
- [Skydive documentation: Getting started, History and datastore](https://skydive.network/documentation/getting-started#history-and-datastore), Skydive project
- [Skydive documentation: Gremlin API](https://skydive.network/documentation/api-gremlin), Skydive project
- [Skydive documentation: CLI, flow capture](https://skydive.network/documentation/cli#flow-capture), Skydive project
- [Skydive documentation: API](https://skydive.network/documentation/api), Skydive project
- [Skydive documentation: Deployment](https://skydive.network/documentation/deployment), Skydive project
- [skydive-project/skydive on GitHub](https://github.com/skydive-project/skydive), Apache License 2.0
- [Skydive v0.28.0 release](https://github.com/skydive-project/skydive/releases/tag/v0.28.0), 17 August 2021, [v0.27.0 release](https://github.com/skydive-project/skydive/releases/tag/v0.27.0), 10 December 2020, and [all releases](https://github.com/skydive-project/skydive/releases)
- [Skydive's newest commit, merging pull request #2448](https://github.com/skydive-project/skydive/commit/a4452f21475423ba507db191901357fec8ac98fe), 17 July 2024
- [agent/agent.go](https://github.com/skydive-project/skydive/blob/master/agent/agent.go), [analyzer/server.go](https://github.com/skydive-project/skydive/blob/master/analyzer/server.go), [flow/client/flow_client.go](https://github.com/skydive-project/skydive/blob/master/flow/client/flow_client.go) and [flow/flow.proto](https://github.com/skydive-project/skydive/blob/master/flow/flow.proto), Skydive source code, master branch
