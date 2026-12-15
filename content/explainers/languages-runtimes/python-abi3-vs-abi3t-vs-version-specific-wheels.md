---
# Skeleton from Lead mdabxqiz (Python Insider), picked 2026-12-15.
# Written to docs/editorial/comparison-writing-guide.md. published and
# reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Python abi3 vs abi3t vs version-specific wheels in 3.15"
description: "abi3 now loads only on GIL builds, abi3t also on free-threaded ones after a port: builds, source changes and wheels per release compared."
kind: comparison
vertical: languages-runtimes
tags: ["python", "c-extensions", "stable-abi", "free-threading", "packaging"]
published: "2026-12-15T22:48:01+05:30"
verified: 2026-12-15
reviewer: johan-s
reviewed: "2026-12-15T23:08:15+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: option-a-vs-option-b.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
---

In Python 3.15, "instead of a Stable ABI, we now have _two_ Stable ABIs," [writes Petr Viktorin on Python Insider](https://blog.python.org/2026/12/abi3t/). The classic one, `abi3`, now promises to load only on builds that keep the GIL. The new one, `abi3t` from [PEP 803](https://peps.python.org/pep-0803/#abstract), hides the `PyObject` layout. One wheel tagged `abi3.abi3t` then loads on both GIL and free-threaded builds of 3.15 and later, at the price of source changes. Version-specific wheels need no changes, but one build per Python version and per build type.

The wheel count is where this bites. The same post counts [150 wheels in MarkupSafe 3.0.4](https://blog.python.org/2026/12/abi3t/): "20 platforms _times_ 9 CPython versions, minus some unsupported combinations." So for a C extension you maintain on 3.15: which of the three do you build, what does each promise, and how many wheels does each leave you shipping? We answer the same questions for all three, from PEP 803, the 3.15 documentation and the post.

## TL;DR

- **Version-specific wheels** (`cp315`, `cp315t`) compile against one minor version's full ABI, so each loads only on that version and that build type, and every new release needs new wheels.
- **`abi3`** (`Py_LIMITED_API`) compiles against the Limited API once and loads on every GIL-enabled CPython from its version up; free-threaded builds refuse it, so they still need version-specific `cp315t` wheels.
- **`abi3t`** (`Py_TARGET_ABI3T`), built together with `abi3` as one `abi3.abi3t` wheel, loads on GIL and free-threaded 3.15 and later, but only after you port type definitions and module initialisation.
- They differ most in what you trade for fewer wheels: the full API and the most wheels; the Limited API and fewer; a port and one wheel per platform.
- We infer: keep version-specific wheels if you need APIs outside the Limited API, keep `abi3` while free-threaded users are few, and port to `abi3t` once you can drop 3.14.

## One extension, three builds, four interpreters

All three options start from the same C source and end as wheels that an installer matches against the running interpreter. The difference is which interpreters a wheel promises to load on: a [version-specific ABI](https://docs.python.org/3.15/c-api/stable.html#c-api-and-abi-stability) holds for one minor release, while a [Stable ABI](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces) lets one build load on many.

The diagram sends one extension through each option to four interpreters: 3.15 with the GIL, free-threaded 3.15t, and 3.16 in both builds. Version-specific wheels need two builds for 3.15 and two more for 3.16. One `abi3` wheel covers the GIL column, and the free-threaded column still needs its own wheel per version. The ported source, built once as `abi3.abi3t`, reaches all of them.

```mermaid
%% title: One C extension through each option to the interpreters it loads on
flowchart LR
  subgraph V["Version-specific wheels"]
    V1["Same C source"] --> V2["cp315-cp315 wheel"]
    V1 --> V3["cp315-cp315t wheel"]
    V2 --> V4["3.15: loads"]
    V3 --> V5["3.15t: loads"]
    V2 -.-> V6["3.16 and 3.16t: rebuild both"]
  end
  subgraph A["abi3: Py_LIMITED_API"]
    A1["Same C source"] --> A2["cp315-abi3 wheel"]
    A2 --> A3["3.15 and 3.16: load"]
    A2 -.-> A4["3.15t and 3.16t: refused"]
    A1 --> A5["cp315t, cp316t wheels for free-threaded"]
  end
  subgraph T["abi3t: Py_TARGET_ABI3T"]
    T1["Ported C source: PEP 697, PEP 793"] --> T2["cp315-abi3.abi3t wheel"]
    T2 --> T3["3.15 and 3.16: load"]
    T2 --> T4["3.15t and 3.16t: load"]
  end
```

## Version-specific wheels: the full C API, rebuilt every release

Version-specific wheels are optimising for reach into the whole C API; they pay in rebuilds. CPython's ABI is [compatible only within a minor release](https://docs.python.org/3.15/c-api/stable.html#c-api-and-abi-stability): code compiled for 3.10.0 works on 3.10.8, "but will need to be compiled separately for 3.9.x and 3.11.x." Viktorin's post puts it more bluntly: the public ABI ["can (and usually does) break with every 3.x.0 release"](https://blog.python.org/2026/12/abi3t/#cpythons-abi).

The best case is scope. The Stable ABIs cover a subset of the C API, the [Limited API](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces). A version-specific build can use everything, including C API functions inlined or replaced by macros, an inlining the Stable ABI [disables, "possibly reducing performance"](https://docs.python.org/3.15/c-api/stable.html#stable-abi-scope-and-performance). The 3.15 release notes say extensions that cannot switch to `abi3t` should [keep building `abi3` and the version-specific `cp315t` separately](https://docs.python.org/3.15/whatsnew/3.15.html#pep-803-stable-abi-for-free-threaded-builds).

The free-threaded build is a separate target here. PEP 803's compatibility table lists [`cp315-cp315` and `cp315-cp315t`](https://peps.python.org/pep-0803/#compatibility-overview) as two wheels, each loading only on its own 3.15 build and on no 3.16 build.

## abi3: one build for every GIL-enabled release

`abi3` is optimising for one build across many releases; it pays in API scope, and now in reach. You opt in by defining [`Py_LIMITED_API`](https://docs.python.org/3.15/c-api/stable.html#c.Py_LIMITED_API), which the 3.15 documentation now describes as "Target `abi3`, that is, non-free-threaded builds of CPython."

The best case has held since [Python 3.2](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces). An extension built for [Stable ABI 3.x "is ABI-compatible with Python 3.x and above"](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces), so one wheel per platform covers every later GIL-enabled release. The post's example: an extension built for the Stable ABI of 3.12 ["will work with 3.13, 3.14, 3.15, and any later version"](https://blog.python.org/2026/12/abi3t/#cpythons-abi).

That promise has narrowed. PEP 803 defines `abi3` 3.x as [compatible with "GIL-enabled builds of CPython 3.x and above"](https://peps.python.org/pep-0803/#stable-abi-for-free-threaded-builds). [Viktorin](https://blog.python.org/2026/12/abi3t/) is candid about it: the promise "now only applies to _non-free-threading_ builds," and "we technically broke the promise. Sorry for that!" He adds that non-free-threading builds [might be discontinued "even before Python 4.0"](https://blog.python.org/2026/12/abi3t/). We infer that an `abi3`-only project is betting on how long GIL-enabled builds last.

## abi3t: the Stable ABI that hides PyObject

`abi3t` is a Stable ABI for free-threaded Python, added in 3.15, that makes the `PyObject` structure opaque. It is optimising for one build that loads everywhere; it pays in source changes. PEP 803 bases it on [the existing `abi3` but makes `PyObject` opaque](https://peps.python.org/pep-0803/#abstract), and says "In practice, abi3t 3.15 will be compatible with abi3 3.15."

You opt in with [`Py_TARGET_ABI3T`](https://docs.python.org/3.15/c-api/stable.html#c.Py_TARGET_ABI3T), whose value must be [3.15 or higher](https://peps.python.org/pep-0803/#recommendations-for-build-tools). An extension can be compiled [for both `abi3` and `abi3t` at the same time](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces), and the result loads on both build types. Build tools do this by [defining both macros, or `Py_LIMITED_API` with free-threaded headers](https://peps.python.org/pep-0803/#recommendations-for-build-tools). The release notes name [meson-python, scikit-build-core and Maturin](https://docs.python.org/3.15/whatsnew/3.15.html#pep-803-stable-abi-for-free-threaded-builds) as tools with `abi3t` support.

What opacity means in code: `PyObject` fields [may not be directly accessed](https://peps.python.org/pep-0803/#implications), so `o->ob_type` becomes `Py_TYPE(o)`. `sizeof(PyObject)` no longer works, and the struct cannot be embedded in your own structs. The post calls `PyObject` ["Stable ABI's biggest wart"](https://blog.python.org/2026/12/abi3t/), and bets that once it is dealt with, the rest can stay stable "for another decade or two."

## Free-threaded builds refuse abi3 because it fixes the PyObject layout

The classic Stable ABI fails on free-threaded Python because it bakes in the memory layout of `PyObject`, and free-threading had to change that layout. `abi3t` hides the layout, so it survives the change.

The post walks the mechanism. `PyObject` has two fields, a reference count and a type, each 8 bytes on 64-bit platforms, and that layout is ["essentially unchanged since 1990"](https://blog.python.org/2026/12/abi3t/). Free-threading needed a new reference-counting scheme, so the structure "needed to change, which means the Stable ABI would break." An extension type built for `abi3` expects its own data at a 16-byte offset after the header. Module definitions had a fixed layout based on `PyObject` too.

**Version-specific wheels** sidestep the problem: `cp315t` is compiled against the free-threaded layout itself.

**`abi3`** wheels are refused. Free-threaded interpreters [only recognise the `abi3t` filename tag](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces). If an `abi3` module still reaches the import system, `PyModuleDef_Init()` will [detect it, emit an informative message and raise an exception](https://peps.python.org/pep-0803/#check-for-non-free-threaded-abi-in-free-threading-builds).

**`abi3t`** wheels load on both. "Both free-threaded and non-free-threaded builds will load `.abi3t.so` extensions," says [the migration guide](https://docs.python.org/3.15/howto/abi3t-migration.html#tagging-and-distribution).

## abi3t needs per-type data and a new module export hook

Porting to `abi3t` takes two structural changes: instance structs lose their `PyObject` header and use [PEP 697](https://peps.python.org/pep-0697/#relative-basicsize) type data, and module initialisation moves to the [PEP 793](https://peps.python.org/pep-0793/#the-export-hook) export hook. Version-specific and `abi3` builds need neither. PEP 803 warns that `abi3t` ["will require extension authors to make significant changes to their code"](https://peps.python.org/pep-0803/#source-changes-are-necessary-in-extensions).

For types, the [migration guide](https://docs.python.org/3.15/howto/abi3t-migration.html#custom-type-definitions) has you keep only the type's own fields and pass a negative `basicsize`. Our own sketch of the change:

```c
/* Before: the instance struct embeds the object header. */
typedef struct {
    PyObject_HEAD
    long count;
} CounterObject;

/* After: only the type's own fields; CPython places them. */
typedef struct {
    long count;
} CounterData;

/* In the PyType_Spec: .basicsize = -sizeof(CounterData) */
/* At each access: CounterData *d = PyObject_GetTypeData(self, cls); */
```

Here `cls` is the defining class, from a `METH_METHOD` argument or a type token, [never `Py_TYPE` for a subclassable type](https://docs.python.org/3.15/howto/abi3t-migration.html#custom-type-data-access). Members take the [`Py_RELATIVE_OFFSET` flag](https://docs.python.org/3.15/howto/abi3t-migration.html#custom-type-definitions).

For modules, `PyInit_<name>` gives way to [`PyModExport_<name>`](https://docs.python.org/3.15/howto/abi3t-migration.html#module-export-hook), which returns a slot array that includes the new `Py_mod_abi` slot. `PyModule_GetDef()` becomes [`PyModule_GetToken()`](https://docs.python.org/3.15/howto/abi3t-migration.html#associated-pymoduledef).

Two limits. A type with variable-sized items ["cannot be ported to `abi3t` 3.15"](https://docs.python.org/3.15/howto/abi3t-migration.html#avoiding-variable-sized-types). And loading is not thread safety: PEP 803 makes extensions loadable on free-threaded Python, ["but not necessarily ones that are thread-safe without a GIL"](https://peps.python.org/pep-0803/#new-api).

## Installers match the abi3.abi3t tag set to the running build

An `abi3t` wheel carries the compressed ABI tag set [`abi3.abi3t` with a Python tag for its minimum version](https://peps.python.org/pep-0803/#recommendations-for-build-tools), and an installer takes it wherever either tag fits the running build. PEP 803 asks installers to [allow `abi3t` wheels for free-threaded builds wherever they allow `abi3` wheels](https://peps.python.org/pep-0803/#recommendations-for-installers) for otherwise equal GIL builds.

**Version-specific wheels** carry one exact pair, such as `cp315-cp315` or `cp315-cp315t`, and match only that interpreter.

**`abi3`** wheels carry the minimum version: `cp315-abi3` matches 3.15 and later GIL builds. The documentation leaves the floor to tooling: the user ["or their packaging tool"](https://docs.python.org/3.15/c-api/stable.html#stable-application-binary-interfaces) must keep a 3.10 Stable ABI build off older Pythons.

**`abi3t`** wheels name both ABIs. A wheel tagged `cp315-abi3.abi3t` is [compatible with 3.15, 3.16 and later](https://peps.python.org/pep-0803/#recommendations-for-build-tools). The migration guide's example file is [`myproject-1.0-cp315-abi3.abi3t-macosx_11_0_arm64.whl`](https://docs.python.org/3.15/howto/abi3t-migration.html#tagging-and-distribution). Both tags are needed because [older installers](https://peps.python.org/pep-0803/#making-abi3t-compatible-with-abi3), built on a `packaging` library not updated for `abi3t`, do not treat `abi3t` as compatible with GIL-enabled builds.

Inside the wheel, the extension file is named `.abi3t.so`. A GIL-enabled 3.15 lists [`.abi3.so` and `.abi3t.so` among its suffixes](https://peps.python.org/pep-0803/#the-abi3t-wheel-and-filename-tags); 3.15t lists `.abi3t.so` but not `.abi3.so`.

## Wheels per release: from two per version down to one per platform

Per platform, version-specific wheels cost two per supported Python version, `abi3` costs one plus a free-threaded wheel per version, and `abi3.abi3t` costs one for every version from 3.15 on.

The cost is real today. PEP 803 notes that [cryptography shipped 48 wheel files](https://peps.python.org/pep-0803/#cryptography) with its most recent release. It quotes cryptography maintainer Alex Gaynor: "as long as we have O(1) builds, that's ok." What the maintainers will not do is a new build for every Python release.

A worked example, our arithmetic: take MarkupSafe's 20 platforms, support 3.15 and 3.16, and assume each platform has both build types.

- **Version-specific:** 20 platforms × 2 versions × 2 builds = 80 wheels. Python 3.17 adds 40 more.
- **`abi3` plus free-threaded wheels:** 20 `cp315-abi3` wheels plus 20 × 2 `cp3XXt` wheels = 60. Python 3.17 adds 20.
- **`abi3.abi3t`:** 20 `cp315-abi3.abi3t` wheels. Python 3.17 adds none.

The flip point is 3.14. CPython headers [will not compile for `abi3t` for 3.14 and earlier](https://peps.python.org/pep-0803/#no-backwards-compatibility-now), so while you support 3.14, its wheels ship alongside the `abi3.abi3t` set.

## Trade-offs

Each cell summarises a section above, where its source is linked.

| Question | Version-specific (`cp315`, `cp315t`) | `abi3` | `abi3t` (`abi3.abi3t`) |
|---|---|---|---|
| Optimises for | The full C API | One build for all GIL releases | One build for every build type |
| ABI promise | One minor release, one build type | GIL-enabled CPython 3.x and above | GIL and free-threaded CPython 3.x and above, x ≥ 15 |
| 3.15, 3.15t, 3.16 | One of them per wheel | 3.15 and 3.16; 3.15t refuses it | All three |
| Source changes | None | Limited API only | Limited API, PEP 697 type data, PEP 793 export hook, opaque `PyObject` |
| Wheels per release, per platform | Two per Python version | One, plus one per free-threaded version | One for 3.15 and later |
| Wheel tag | `cp315-cp315`, `cp315-cp315t` | `cp315-abi3` | `cp315-abi3.abi3t` |
| Compile switch | Neither macro | `Py_LIMITED_API` | `Py_LIMITED_API` and `Py_TARGET_ABI3T` |

## Which to reach for, and when

This section is our inference from the facts above; no Source ranks the three.

**Reach for version-specific wheels when** you need APIs outside the Limited API, or every bit of inlined speed. Watch the release calendar: each new minor version and build type needs new wheels. You have outgrown them when the wheel matrix costs more CI time than a port would.

**Reach for `abi3` when** your extension already fits the Limited API and most of your users run GIL-enabled builds. Pair it with `cp315t` wheels for the free-threaded build. You have outgrown it when free-threaded users grow, or when the per-version `cp3XXt` wheels are the matrix you were trying to avoid.

**Reach for `abi3t` when** you can require 3.15 or later and your types fit fixed-size layouts. The [migration guide](https://docs.python.org/3.15/howto/abi3t-migration.html#why-not-do-this) suggests preprocessor conditionals if you must also build older versions, reasonable down to 3.12. Run your tests [on both builds](https://docs.python.org/3.15/howto/abi3t-migration.html#testing): one wheel does not make your code thread-safe. You have outgrown it when you need an API the Stable ABI lacks, though the post says [3.16 can expand `abi3t` with new APIs](https://blog.python.org/2026/12/abi3t/).

Having all three lets a project move one step at a time. A hard module can stay version-specific while the rest ships as `abi3`. Once 3.14 leaves your support window, one `abi3.abi3t` wheel per platform covers both builds of every release that follows.

## Sources

- Petr Viktorin, [Stable ABI for Free-Threaded Builds](https://blog.python.org/2026/12/abi3t/), Python Insider, 14 December 2026 ("CPython's ABI", "PyObject internals", "The new Stable ABI", "The future").
- Petr Viktorin and Nathan Goldbaum, [PEP 803 – "abi3t": Stable ABI for Free-Threaded Builds](https://peps.python.org/pep-0803/), Final, Python 3.15: Abstract, Motivation (cryptography), Rationale, Specification, Compatibility Overview, Rejected Ideas.
- Petr Viktorin, [PEP 793 – PyModExport: A new entry point for C extension modules](https://peps.python.org/pep-0793/#the-export-hook), Final, Python 3.15: The export hook.
- Petr Viktorin, [PEP 697 – Limited C API for Extending Opaque Types](https://peps.python.org/pep-0697/#relative-basicsize), Final, Python 3.12: Relative `basicsize`.
- Python 3.15 documentation, [C API and ABI Stability](https://docs.python.org/3.15/c-api/stable.html): Stable Application Binary Interfaces, Compiling for Stable ABI, Stable ABI Scope and Performance.
- Python 3.15 documentation, [Migrating to stable ABI for free threading (abi3t)](https://docs.python.org/3.15/howto/abi3t-migration.html): Why not do this, Module export hook, Associated PyModuleDef, Custom type definitions, Custom type data access, Avoiding variable-sized types, Tagging and distribution, Testing.
- Python 3.15 documentation, [What's New in Python 3.15](https://docs.python.org/3.15/whatsnew/3.15.html#pep-803-stable-abi-for-free-threaded-builds): PEP 803 section.
