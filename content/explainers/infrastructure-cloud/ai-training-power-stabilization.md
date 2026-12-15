---
# Skeleton from Lead delv4aii (arxiv.org), picked 2026-12-16.
# Written to docs/editorial/concept-writing-guide.md. published and reviewed
# are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "AI training power oscillations: how datacenters smooth them"
description: "Synchronous AI training swings datacenter power by megawatts at 0.2–3 Hz. How software fill, GPU smoothing and rack storage damp it, at what cost."
kind: concept
vertical: infrastructure-cloud
tags: ["power-smoothing", "ai-infrastructure", "datacenter-power", "energy-storage", "gpu-clusters"]
published: "2026-12-16T00:17:32+05:30"
verified: 2026-12-16
reviewer: johan-s
reviewed: "2026-12-16T00:33:43+05:30"
author: kofi-lindqvist
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
related: [meta-prometheus-supercluster]
---

Meta's [Prometheus supercluster](/ai-ml-systems/meta-prometheus-supercluster/) trains frontier models on GPUs that compute, then communicate, in step. Meta reports [load fluctuations of 30-40% within the cluster](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/), and a major job starting or pausing can shift more than tens of megawatts in seconds. Engineers from Microsoft, OpenAI and NVIDIA traced the same swing [on DGX-H100 racks](https://arxiv.org/html/2508.14318v2#S1.F1). Its energy sits [between 0.2 and 3 Hz](https://arxiv.org/html/2508.14318v2#S3.SS1), a band where long power lines and nearby power plants have resonances of their own. Their answer comes in layers: fill the idle gaps with work, hold each GPU above a power floor, and buffer the rest in rack-level energy storage. This piece puts the swing beside the grid bands it must stay out of, then shows what each layer damps, what it wastes and where it runs out.

## TL;DR

- In synchronous training, thousands of GPUs switch together between compute near their power limit and communication [close to idle power](https://arxiv.org/html/2508.14318v2#S1). In extreme cases, a site's draw can [oscillate by tens of megawatts](https://arxiv.org/html/2508.14318v2#S2.SS3).
- The swing's energy sits at [0.2–3 Hz](https://arxiv.org/html/2508.14318v2#S3.SS1), inside a grid whose [resonances run from about 0.16 Hz to above 60 Hz](https://arxiv.org/html/2508.14318v2#S3.SS2). Utilities answer with limits on ramp rate, dynamic range and spectral energy.
- It matters at scale: training deployments grew [from under 10 MW to over 100 MW](https://arxiv.org/html/2508.14318v2#S2.SS1), and Meta reports [30-40% swings](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/) inside Prometheus.
- Three defences damp it, each at a cost. Software fill burns energy and needs fast telemetry. GPU power smoothing cost [10.5% more energy at a 90% floor in simulation](https://arxiv.org/html/2508.14318v2#S4.SS2). Rack storage wastes none but [needs large capacitance for ramps](https://arxiv.org/html/2508.14318v2#S4.SS3). The paper combines them behind a [telemetry backstop](https://arxiv.org/html/2508.14318v2#S4.SS5).

## The swing is the training loop showing up on the grid

Synchronous training makes datacenter power swing because every GPU does the same thing at the same moment. The paper's authors describe GPUs that [work in lockstep under the bulk synchronous paradigm](https://arxiv.org/html/2508.14318v2#S1): no GPU starts the next iteration until all of them [complete the gradient synchronization phase](https://arxiv.org/html/2508.14318v2#S2.SS2).

Each iteration has two phases. In the **compute phase**, the forward and backward passes run the GPU near its **TDP** (thermal design power, the [maximum allowed power of the GPU](https://arxiv.org/html/2508.14318v2#S4.SS2)). In the **communication phase**, an all-reduce averages gradients across GPUs, and power falls [close to the idle power](https://arxiv.org/html/2508.14318v2#S1). Checkpoint writes are a [less frequent communication phase](https://arxiv.org/html/2508.14318v2#S2.SS2).

One GPU dropping its power is noise. Tens of thousands dropping together is a step in the site's load. The drop repeats [from once per second or less to once every tens of seconds](https://arxiv.org/html/2508.14318v2#S2.SS3), depending on the job's scale. The paper calls the result [power oscillations](https://arxiv.org/html/2508.14318v2#S1): a periodic swing, not a one-off peak.

What does not count: the slow daily curve of demand. Utilities plan that over [5- to 15-minute scheduling intervals](https://arxiv.org/html/2508.14318v2#S3.SS1). The training swing is sub-second to seconds, too fast for that machinery.

## The swing sits at 0.2 to 3 Hz, inside the grid's resonance bands

A training job's power swing has its energy between 0.2 and 3 Hz, and the grid has resonances at and around those frequencies. The paper says AI workload frequencies [fall into the sub-synchronous regime](https://arxiv.org/html/2508.14318v2#S2.SS5). There they can excite transmission resonances and [sub-synchronous resonance (SSR)](https://arxiv.org/html/2508.14318v2#S2.SS5).

```mermaid
%% title: Where the training swing starts, which grid bands it meets, and which layer damps it
flowchart TB
  subgraph DC["Datacenter: one synchronous job, tens of MW"]
    subgraph Rack["Rack"]
      subgraph GPU["GPU"]
        C["Compute phase: near TDP"] --> M["Communication phase: near idle"]
        M --> C
        F["Layer 1, software fill: filler kernels in the gaps"]
        S["Layer 2, power smoothing: ramp rates, floor, stop delay"]
      end
      B["Layer 3, rack energy storage: charge in communication, discharge in compute"]
    end
    W["Site draw swings, energy at 0.2 to 3 Hz"]
    T["Backstop: fast telemetry and FFT bins, then throttle or shed"]
  end
  subgraph Grid["Utility grid"]
    L["Long transmission lines: well below 1 Hz"]
    P["Closely coupled plants: 1 to 2.5 Hz"]
    G["Generator shafts: 7 Hz to well above 100 Hz"]
  end
  M --> W
  W --> L
  W --> P
  W --> G
  F -.-> M
  S -.-> M
  B -.-> W
  T -.-> W
```

Walk it from the GPU outward. Compute runs near TDP; communication falls near idle. GPUs carry [more than 50% of the provisioned power](https://arxiv.org/html/2508.14318v2#S2.SS3) at the server level, so the site's draw follows them. In extreme cases it can [oscillate by tens of megawatts within a single datacenter](https://arxiv.org/html/2508.14318v2#S2.SS3). A Fourier transform (FFT) of a measured job on DGX-H100 racks puts that energy at [0.2–3 Hz](https://arxiv.org/html/2508.14318v2#S3.SS1). On the grid side, the paper lists these bands:

| Band | Frequency | What resonates |
| --- | --- | --- |
| Training power swing | [0.2–3 Hz](https://arxiv.org/html/2508.14318v2#S3.SS1) | FFT energy of a DGX-H100 training job |
| Long transmission lines | [well below 1 Hz](https://arxiv.org/html/2508.14318v2#S3.SS2) | Natural characteristics of long transmission lines |
| Closely coupled sources | [1–2.5 Hz](https://arxiv.org/html/2508.14318v2#S3.SS2) | Units in one plant, or plants close together |
| Shaft torsional modes | [7 Hz to well above 100 Hz](https://arxiv.org/html/2508.14318v2#S3.SS2) | Masses on a turbine-generator shaft |
| Example utility band | [0.1–20 Hz, at most 20% of harmonic energy](https://arxiv.org/html/2508.14318v2#S3.SS1) | What a frequency-domain spec might cap |

The worst outcome is mechanical. When load fluctuations line up with a shaft's torsional resonance, the paper warns of [mechanical fatigue or shaft failure](https://arxiv.org/html/2508.14318v2#S2.SS4), especially in large 2-pole and 4-pole turbines.

## Prometheus and GB300 NVL72 already ship defences

The mitigations are in production hardware, not only in the paper.

**Meta Prometheus.** Meta's [Dynamo Dimmer](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/) adjusts GPU power limits as the cluster nears its electrical ceiling. Meta backs it with [rack-level battery backup (BBU) modules for immediate spikes, capacitor trays for peak smoothing and facility-level battery storage](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/), plus coordination with utilities. The post gives no capacities for any layer.

**NVIDIA GB300 NVL72.** NVIDIA's [power-smoothing post](https://developer.nvidia.com/blog/how-new-gb300-nvl72-features-provide-steady-power-for-ai/#power_smoothing_in_gb300_nvl72) describes two mechanisms. At a workload's start, the power controller caps the GPU's draw and raises the cap gradually. At its end, a "burner" tapers power off at a rate the grid can take, then disengages. The power shelves add [electrolytic capacitors](https://developer.nvidia.com/blog/how-new-gb300-nvl72-features-provide-steady-power-for-ai/#power_smoothing_in_gb300_nvl72). Capacitors fill [about half the power supply's volume, with 65 joules of storage per GPU](https://developer.nvidia.com/blog/how-new-gb300-nvl72-features-provide-steady-power-for-ai/#measured_benefits_and_results). Training the Megatron LLM, NVIDIA measured [peak grid demand 30% lower](https://developer.nvidia.com/blog/how-new-gb300-nvl72-features-provide-steady-power-for-ai/#measured_benefits_and_results).

**The paper's own runs.** Its GPU smoothing tests ran on [GB200](https://arxiv.org/html/2508.14318v2#S4.SS2), and its trace came from [an at-scale job on DGX-H100 racks](https://arxiv.org/html/2508.14318v2#S1.F1).

## Scale turned a rack quirk into a grid problem

Three trends push sites into this. Deployments grew [from under 10 MW to over 100 MW](https://arxiv.org/html/2508.14318v2#S2.SS1). One job can now span [more than a hundred thousand GPUs](https://arxiv.org/html/2508.14318v2#S1). And the amplitude grows with both GPU count and [per-GPU peak power](https://arxiv.org/html/2508.14318v2#S2.SS3).

The feature that causes the swing is the one training is built on. No GPU moves to the next iteration until all have synchronized. That same rule lines up every GPU's power drop. The paper puts the scale of the result plainly: swings that [can amount to tens or hundreds of megawatts](https://arxiv.org/html/2508.14318v2#S1).

A web fleet rarely meets this. We infer the reason: its load is many independent requests whose peaks do not line up, so they average out. A training job is one program on every GPU.

## Utilities write the limit as a ramp rate, a dynamic range and a frequency band

A utility specifies an AI datacenter's power in two domains. In time, it sets a [ramp-up and ramp-down rate](https://arxiv.org/html/2508.14318v2#S3.SS1), typically in megawatts per second (MW/s), and a **dynamic power range**: the short-term deviation allowed before ramp limits apply. In frequency, it names a critical band and a cap on spectral energy inside it.

The paper's examples are a [0.1–20 Hz band with at most 20% of total harmonic energy](https://arxiv.org/html/2508.14318v2#S3.SS1). Dynamic range is usually judged [over sub-second intervals](https://arxiv.org/html/2508.14318v2#S3.SS1), with tolerances often informed by IEC 61000-3-3. The paper gives no numeric ramp rate; that number is the utility's.

The GPU has short-term limits of its own. It can overshoot TDP in **EDP peaks** (electrical design power) on [a 50 ms time scale](https://arxiv.org/html/2508.14318v2#S3.SS3), while holding TDP at a granularity of 1 second. Those peaks reappear in the dynamic-range arithmetic below.

The authors ask utilities to [share resonance and ramp specifications openly](https://arxiv.org/html/2508.14318v2#S5). Today an operator may be designing against a number it has not been given.

## Defence one: fill the gaps with work, at the price of energy and telemetry

Software fill keeps the GPU busy while it waits. When GPU activity or power drops below a threshold, [power-hungry secondary workloads such as GEMM kernels](https://arxiv.org/html/2508.14318v2#S4.SS1) start. The authors' prototype, **Firefly**, shared the GPU through NVIDIA MPS and ran matrix multiplications as filler. It raised power [all the way up to 100% of the TDP](https://arxiv.org/html/2508.14318v2#S4.SS1).

The slowdown to the primary job came down to [under 5%](https://arxiv.org/html/2508.14318v2#S4.SS1). That is a performance figure. The paper gives no energy figure for Firefly, but its Table I rates its energy cost [High](https://arxiv.org/html/2508.14318v2#S4.T1): filler work that produces nothing still burns power.

The hard limit is speed. NVIDIA GPUs report power and activity at [1-100 ms latency](https://arxiv.org/html/2508.14318v2#S4.SS1), and the reliable 100 ms counters are too slow to catch a 20 Hz swing. That would need a filler every 50 ms. Processing power data at 1 ms takes [CPU cores and host-device bandwidth](https://arxiv.org/html/2508.14318v2#S4.SS1). MPS also ties the two workloads into [one failure domain](https://arxiv.org/html/2508.14318v2#S4.SS1).

The operational cost is people. Firefly runs inside the customer's job, so it [requires close collaboration](https://arxiv.org/html/2508.14318v2#S4.SS1) between the customer and the cloud provider.

## Defence two: GPU power smoothing sets a floor, ramp rates and a stop delay

On GB200, power smoothing is a per-GPU profile with three settings. A [ramp-up and ramp-down rate](https://arxiv.org/html/2508.14318v2#S4.SS2), in watts per second, limits how fast power changes. A **minimum power floor (MPF)** holds the GPU's draw up during stable execution, which is how a site meets the utility's dynamic range. A **stop delay** sets how long the GPU stays at the floor with no real work before it ramps down.

The cloud provider can program the profile out-of-band, or the developer in-band. The floor engages and disengages fast, because it runs on [hardware counters and the GPU's power controller](https://arxiv.org/html/2508.14318v2#S4.SS2), not on host software.

The stop delay is a dial between two costs. The paper calls it a trade-off between [performance impact and energy burn](https://arxiv.org/html/2508.14318v2#S4.SS2). Too short, and a long all-reduce drops the GPU to idle anyway. Too long, and the GPU burns at the floor after the job has ended.

NVIDIA's management library, NVML, exposes the knobs on [Blackwell or newer GPUs](https://docs.nvidia.com/deploy/nvml-api/api/group__nvmlPowerSmoothing.html#power-smoothing-information). It takes a floor as a percentage, ramp rates in mW/s and a ramp-down hysteresis in ms, with root access. We infer that the hysteresis is the paper's stop delay. In `nvidia-smi`, the [Power Smoothing section](https://docs.nvidia.com/deploy/nvidia-smi/index.html) shows the active profile's values.

## Power smoothing burns 10.5% more energy at a 90% floor

In the paper's simulation, GPU power smoothing with the floor at 90% of TDP cost a [total energy overhead of 10.5%](https://arxiv.org/html/2508.14318v2#S4.SS2). The floor is the cost knob. A high floor [will maximize the energy burn](https://arxiv.org/html/2508.14318v2#S4.SS2), but it meets the dynamic range with the least performance impact.

Here is the scale of that, with our arithmetic. A job drawing 100 MW for 24 hours uses 2,400 MWh. At the simulated 10.5% overhead, that is about 252 MWh more a day. The paper gives no electricity price, so we do not convert it to money.

The second limit is range. GB200 allows a [maximum MPF of 90% of TDP and a minimum EDP of 1.1 times TDP](https://arxiv.org/html/2508.14318v2#S4.SS2), which leaves at least 20% of TDP as dynamic range. We infer that band runs from 0.9 to 1.1 times TDP. The paper's example is a utility that grants [a 10 MW dynamic range on a 100 MW job](https://arxiv.org/html/2508.14318v2#S4.SS2). That is 10%, which GPU power smoothing cannot meet today.

The third limit is wear. GB200 carries a [built-in lifetime counter](https://arxiv.org/html/2508.14318v2#S4.SS2) because the feature's durability is limited. The authors call its expected life reasonable against a typical 5-year GPU lifetime.

## Defence three: rack-level energy storage wastes nothing but runs out on ramps

Energy storage moves energy in time instead of burning it. In the paper's words, it [does not waste energy](https://arxiv.org/html/2508.14318v2#S4.SS3) to solve the problem. It charges during low-power communication phases and releases energy during compute. That could potentially even reduce peak power needs.

The authors' best-case storage has four properties: it [can directly measure the load](https://arxiv.org/html/2508.14318v2#S4.SS3), holds enough capacitance, meets sudden rises and drops, and switches between charging and discharging quickly. They place it in the rack. The rack already holds the AC-DC converters, so a DC energy store fits beside them.

The limit is capacity. Ramp-up and ramp-down [can require very large capacitance](https://arxiv.org/html/2508.14318v2#S4.SS3), which would be expensive in money, rack space and embodied carbon. Those events are rare, so building for them [does not necessarily pay off](https://arxiv.org/html/2508.14318v2#S4.SS3).

NVIDIA's 65 J per GPU shows the scale, with our arithmetic. Taking 1 kW as a round illustration, 65 J covers a 1 kW gap for 65 ms. We infer that capacitors of this size can damp an oscillation's cycles but cannot carry a multi-second ramp alone.

## Three defences side by side, and how the paper combines them

No single defence covers every spec, so the paper combines GPU power smoothing with rack-level energy storage and adds software fill where specs are tight. Storage damps oscillation without wasting energy. Smoothing [meets the ramp-up and ramp-down specs](https://arxiv.org/html/2508.14318v2#S4.SS3) and covers when storage runs out. The authors call this pairing [optimal from wasted energy, cost, and space perspectives](https://arxiv.org/html/2508.14318v2#S4.SS3).

| Defence | Mechanism | What it damps | Energy cost | Hard limit | Place in the combined design |
| --- | --- | --- | --- | --- | --- |
| Software fill (Firefly) | [Filler GEMM kernels start when activity drops](https://arxiv.org/html/2508.14318v2#S4.SS1) | [Swing amplitude, up to 100% of TDP](https://arxiv.org/html/2508.14318v2#S4.SS1) | [No figure; Table I: High](https://arxiv.org/html/2508.14318v2#S4.T1); [primary job under 5% slower](https://arxiv.org/html/2508.14318v2#S4.SS1) | [100 ms counters too slow for 20 Hz](https://arxiv.org/html/2508.14318v2#S4.SS1) | [Added where dynamic range is stricter than 90% MPF allows](https://arxiv.org/html/2508.14318v2#S4.SS4) |
| GPU power smoothing | [Ramp rates, minimum power floor, stop delay](https://arxiv.org/html/2508.14318v2#S4.SS2) | [Ramps; swing down to the floor](https://arxiv.org/html/2508.14318v2#S4.SS2) | [10.5% at a 90% floor (simulated)](https://arxiv.org/html/2508.14318v2#S4.SS2) | [MPF at most 90%: at least 20% of TDP left](https://arxiv.org/html/2508.14318v2#S4.SS2) | [Ramp specs, and cover when storage runs out](https://arxiv.org/html/2508.14318v2#S4.SS3) |
| Rack-level energy storage | [Charges in communication, discharges in compute](https://arxiv.org/html/2508.14318v2#S4.SS3) | [Oscillation amplitude; can cut peak power](https://arxiv.org/html/2508.14318v2#S4.SS3) | [None wasted; Table I: Low](https://arxiv.org/html/2508.14318v2#S4.T1) | [Ramps need very large capacitance](https://arxiv.org/html/2508.14318v2#S4.SS3) | [Main damper, sharing state of charge with the GPU](https://arxiv.org/html/2508.14318v2#S4.SS3) |

The pairing is a co-design: the rack storage and the GPU should be able to [communicate regarding the state of charge](https://arxiv.org/html/2508.14318v2#S4.SS3). Between the first two rows, the paper finds [similar energy overheads](https://arxiv.org/html/2508.14318v2#S4.SS4), but hardware is more reliable at scale and needs no extra host resources. For larger sites, it says [long storage battery systems (BESS)](https://arxiv.org/html/2508.14318v2#S4.SS4) should also be considered.

## The backstop watches the spectrum and sheds load

The last layer assumes the others will sometimes fail. A telemetry backstop [continuously monitors power waveforms](https://arxiv.org/html/2508.14318v2#S4.SS5) across the datacenter. It uses fine-grained, low-latency telemetry and real-time spectral analysis, such as watching FFT bins, to catch a problem frequency as it emerges.

Its response is tiered. First comes [soft throttling or load shaping](https://arxiv.org/html/2508.14318v2#S4.SS5). If that fails, circuit-level power shedding or coordinated disconnects follow, executed with site-specific infrastructure logic.

At 3 a.m., that splits the work in two. Smoothing and storage act in the GPU and the rack, in milliseconds, with nobody involved. We infer that the backstop is what should page a person: a growing FFT bin means the automatic layers are losing. The decision to shed a circuit stops training for real. The paper sets no thresholds, so each site must choose its own.

## Power smoothing is not power capping

Smoothing and capping both set GPU power limits, at opposite ends. **Power capping** lowers the ceiling so a cluster stays under its electrical limit; Meta's Dynamo Dimmer [adjusts GPU power limits](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/) as the cluster nears that ceiling. **Power smoothing** raises the floor and limits the rate of change, so the draw stays steady.

We infer the boundary from the two Sources. Capping protects the site's own breakers and contract from too much power. Smoothing protects the grid from power that changes too fast or at the wrong frequency. A capped job can still oscillate, and a smoothed job can still exceed its ceiling. Prometheus runs both kinds of layer, which fits that reading.

## What understanding the swing makes possible

You can now measure the right thing. Sample your job's power fast, run an FFT, and look for energy between 0.2 and 3 Hz. On Blackwell GPUs, read the active smoothing profile in `nvidia-smi` and note its floor; every point of floor is energy spent for steadiness. Then ask your utility for its ramp rate, dynamic range and frequency band, in numbers.

You can also design the job itself. The authors ask framework builders to explore [less synchronous, more power-aware training](https://arxiv.org/html/2508.14318v2#S5): asynchronous techniques, staggered scheduling, and overlap of compute and communication. They want industry standards for telemetry and load signalling built in [open forums such as the Open Compute Project](https://arxiv.org/html/2508.14318v2#S5).

The hopeful part is in the storage row of the table. Energy a job burns at the floor today can instead be banked in the rack during communication and spent in the next compute phase. We infer that the more the rack can bank, the lower the floor needs to sit, and the less energy steadiness costs.

## Sources

- Esha Choukse et al. (Microsoft, OpenAI, NVIDIA), ["Power Stabilization for AI Training Datacenters"](https://arxiv.org/abs/2508.14318), arXiv:2508.14318v2, 21 August 2025 ([HTML](https://arxiv.org/html/2508.14318v2)).
- Kevin Lee, Yashar Bayani, Ahmed Sharif, Yee Jiun Song, ["Inside Prometheus: Meta's Journey to a Gigawatt-Scale Supercluster"](https://engineering.fb.com/2026/10/19/data-center-engineering/inside-prometheus-meta-gigawatt-scale-supercluster/), Engineering at Meta, 19 October 2026.
- Rouslan Dimitrov, Harry Petty, Neeraj Srivastava, Mathias Blake, ["How New GB300 NVL72 Features Provide Steady Power for AI"](https://developer.nvidia.com/blog/how-new-gb300-nvl72-features-provide-steady-power-for-ai/), NVIDIA Technical Blog, 28 July 2025.
- NVIDIA, ["NVML API Reference: Power Smoothing"](https://docs.nvidia.com/deploy/nvml-api/api/group__nvmlPowerSmoothing.html).
- NVIDIA, ["nvidia-smi documentation"](https://docs.nvidia.com/deploy/nvidia-smi/index.html).
