---
# Skeleton from Lead y2yoguui (namios.dev), picked 2026-12-26.
# Follows docs/editorial/comparison-writing-guide.md. published and reviewed
# are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Nix vs nami: local evaluation or a signed catalog lookup"
description: "How Nix and nami turn a package name into the same /nix/store path, what each costs in speed, trust and customisation, and which to pick."
kind: comparison
vertical: infrastructure-cloud
tags: ["nix", "nami", "nixpkgs", "package-management", "supply-chain"]
published: "2026-12-24T23:29:01+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: mira-vance
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: option-a-vs-option-b.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
related: [redis-github-actions-credential-breach]
---

Searching the nixpkgs package collection took 1.3 seconds with `nix search` on Nix 2.35.6 and 11 milliseconds with nami 0.18.7. That is [the benchmark of nami's maker, Shio Labs](https://namios.dev/blog/nixpkgs-without-evaluating), run on 19 November 2026 with no hardware stated. Both tools install the same signed archives from cache.nixos.org into the same `/nix/store`. They differ in one step: Nix evaluates nixpkgs on your machine to turn a name into a store path, and nami looks the path up in a signed catalog. So where should a name become a store path: on your machine, or in a catalog someone else signed?

## TL;DR

- **Nix** evaluates nixpkgs, ["a large program in the Nix language"](https://namios.dev/blog/nixpkgs-without-evaluating), on your machine to work out a package's store path, then fetches that path's signed archive from cache.nixos.org.
- **nami** [looks the store path up in a signed catalog](https://namios.dev/docs/reference/how-it-works#the-catalog), evaluated once per nixpkgs release, then downloads and checks the same archives itself.
- They differ most in where a name becomes a path. In [Shio Labs' benchmark](https://namios.dev/blog/nixpkgs-without-evaluating) of Nix 2.35.6 and nami 0.18.7, that step is the gap between 1.3 s and 11 ms for a search. It is also why nami "mostly can't" express what Nix's overlays and overrides can.
- We infer: reach for Nix when you change packages or need the Nix language. Reach for nami when you want stock nixpkgs packages quickly on the distribution you already run, and you accept one more signer and alpha software.

## One `install ripgrep`, resolved in two places

Both tools put prebuilt nixpkgs packages on a machine. Shio Labs' post counts ["over 140,000"](https://namios.dev/blog/nixpkgs-without-evaluating) packages in nixpkgs, most of them already built, with the results on cache.nixos.org, signed. It splits an install into two halves. The first turns a name into a store path, a directory such as `/nix/store/<hash>-ripgrep-15.2.0`. The second fetches that path from the binary cache, checks its signature and unpacks it. In the post's words, "The second half is cheap and the same for everyone." The two options differ only in the first half.

The diagram is ours, drawn from that post and each tool's documentation. Read each row left to right. Nix evaluates nixpkgs, finds ripgrep's derivation (its build recipe) and works out the store path. nami looks the same path up in a catalog it fetched earlier. From the store path onward the boxes match: a signed `.narinfo` file (the path's metadata), the archive it describes, `/nix/store`, and [the profile](https://namios.dev/blog/nixpkgs-without-evaluating), the tree of links behind your `PATH`.

```mermaid
%% title: One install of ripgrep through Nix and through nami
flowchart LR
  subgraph N["Nix: the name becomes a path on your machine"]
    N1["nix profile add ripgrep"] --> N2["Evaluate nixpkgs in the Nix language"]
    N2 --> N3["Derivation for ripgrep"]
    N3 --> N4["Store path of ripgrep"]
    N4 --> N5["cache.nixos.org: signed .narinfo, then the archive (NAR)"]
    N5 --> N6["/nix/store"]
    N6 --> N7["Versioned profile"]
  end
  subgraph M["nami: the name becomes a path in a signed catalog"]
    M1["nami install ripgrep"] --> M2["Look ripgrep up in the signed catalog"]
    M2 --> M4["Store path of ripgrep"]
    M4 --> M5["cache.nixos.org: signed .narinfo, then the archive (NAR)"]
    M5 --> M6["/nix/store"]
    M6 --> M7["New generation of the profile (a change)"]
  end
```

## Nix: evaluate nixpkgs on the machine, then substitute

Nix's manual opens with what it is: ["Nix is a purely functional package manager."](https://nix.dev/manual/nix/2.35/) Its language ["is designed for conveniently creating and composing derivations"](https://nix.dev/manual/nix/2.35/language/#nix-language), the recipes packages are built from. Nix is optimising for packages you can program; it pays by running that program on every machine.

The store path is where the cost comes from. Its hash is ["a cryptographic hash of the package's build dependency graph"](https://nix.dev/manual/nix/2.35/). For an input-addressed output, the path ["is a function not of the output itself, but of the derivation that produced it"](https://nix.dev/manual/nix/2.35/store/derivation/outputs/input-address#input-addressing-derivation-outputs). So Nix needs the derivation first. The manual's word is [instantiate](https://nix.dev/manual/nix/2.35/glossary#gloss-instantiate): "Translate a derivation expression into a store derivation." Shio Labs' post states the cost: working out the hash ["means evaluating the build, and everything it depends on"](https://namios.dev/blog/nixpkgs-without-evaluating).

The second half is substitution. A [substituter](https://nix.dev/manual/nix/2.35/glossary#gloss-substituter) is "An additional store from which Nix can obtain store objects instead of building them", and [the default one](https://nix.dev/manual/nix/2.35/command-ref/conf-file#conf-substituters) is `https://cache.nixos.org/`. With [`require-sigs`](https://nix.dev/manual/nix/2.35/command-ref/conf-file#conf-require-sigs) on, its default, any non-content-addressed path added or copied to the store "must have a signature by a trusted key". The [default trusted key](https://nix.dev/manual/nix/2.35/command-ref/conf-file#conf-trusted-public-keys) is `cache.nixos.org-1`. The signature sits in the path's [`.narinfo`](https://nix.dev/manual/nix/2.35/protocols/binary-cache/narinfo#narinfo-format), beside its references and the hash of its archive, a NAR.

## nami: look the path up in a signed catalog, then fetch the same archives

nami installs from nixpkgs without evaluating Nix because the evaluation has already run, once, somewhere else. ["For each nixpkgs release, nami evaluates it once, ahead of time, and writes one index"](https://namios.dev/blog/nixpkgs-without-evaluating): every package's store paths, version, description, licence and apps. Then, in the post's words, "On your computer, `nami install ripgrep` is a lookup in that file." nami is optimising for that lookup; it pays in answers it cannot change. Search is the same lookup, which is why it ["takes milliseconds and works offline"](https://namios.dev/blog/nixpkgs-without-evaluating).

nami is not a wrapper around Nix. [The README](https://github.com/shiolabs/nami) says it does not depend on Nix or the Nix language, so the second half is its own code. It [implements the binary cache protocol](https://namios.dev/docs/reference/how-it-works#downloading). Each path's `.narinfo` "must be signed by a trusted key (cache.nixos.org's is built in)". The archive is checked against it: "Each archive must match the hash in the narinfo." nami records paths in its database only when the whole closure, the path plus everything it references, is unpacked. It still installs into `/nix/store`, because nixpkgs programs [contain `/nix/store` paths](https://namios.dev/blog/nixpkgs-without-evaluating) and break when moved.

## Who signs what: nami adds a catalog signer to the cache.nixos.org key

The archives nami installs are vouched for by [cache.nixos.org's key, the same key Nix checks](https://namios.dev/blog/nixpkgs-without-evaluating). The catalog adds a second signer: an ed25519 key that decides what store path a name means. nami's own catalogs [are made and signed on GitHub's runners](https://github.com/shiolabs/nami/blob/main/SECURITY.md), with a key trusted for catalogs alone.

**Nix** trusts one key for substituted archives by default, [`cache.nixos.org-1`](https://nix.dev/manual/nix/2.35/command-ref/conf-file#conf-trusted-public-keys). The name-to-path mapping needs no signer, because your machine computes it. The post calls that mapping ["the thing your own evaluation would otherwise have produced"](https://namios.dev/blog/nixpkgs-without-evaluating). We infer that Nix's answer is as trustworthy as the nixpkgs source you evaluate.

**nami** states the cost: ["Whoever controls the catalog decides what `nami install firefox` means."](https://namios.dev/blog/nixpkgs-without-evaluating) So it takes only a catalog signed with a key the computer trusts, and [the installer adds the publisher's key](https://namios.dev/docs/reference/how-it-works#the-signature). An unsigned catalog needs an explicit `nami update --unsigned`. The catalog-only key arrived in [0.22.8, on 29 November 2026](https://github.com/shiolabs/nami/blob/main/CHANGELOG.md). Release keys ["stay off GitHub"](https://github.com/shiolabs/nami/blob/main/SECURITY.md), and a catalog key cannot sign a nami release. No Source names the organisation behind "the publisher" or prints the key's fingerprint; we read the post, that signature section and `SECURITY.md`.

We infer one limit of the catalog key: it cannot forge an archive that cache.nixos.org signed. A signed catalog [can also name its own binary caches](https://namios.dev/docs/reference/how-it-works#channels-and-pins). The documentation says that "adds no trust, because the catalog's signer already determines what every name installs". A signing key on CI runners is worth guarding, as [our Redis case study](/infrastructure-cloud/redis-github-actions-credential-breach/) shows.

## Search and install time: what the 19 November benchmark measured

In [Shio Labs' table](https://namios.dev/blog/nixpkgs-without-evaluating), Nix 2.35.6 against nami 0.18.7 on 19 November 2026, a search took 1.3 s against 11 ms. A new computer with three tools installed took 8.4 s against 4.3 s. Starting a project's tools again took 0.07 s against 8 ms. The row "What you install" was 114 MB against 33 MB. Each figure is "the middle of three runs, each in a new container".

[The benchmark script](https://github.com/shiolabs/nami/blob/main/tests/bench/nami-vs-nix.sh), as it stands in the repository, says what each row runs. Search is `nix search` against `nami search`, each with nixpkgs or the catalog already fetched. The three tools are ripgrep, jq and htop: one `nix profile add` against `nami update`, which fetches the catalog, plus `nami install`. The restart row is each tool's third run. The size row sets the closure of Nix in the `nixos/nix` image against nami's one binary.

The post gives one caveat itself: ["The search row is `nix search`, which evaluates; search.nixos.org and nix-index are a different story."](https://namios.dev/blog/nixpkgs-without-evaluating) The script gives a second: times "depend on your network and computer; the ratios are what to compare". Third, Nix keeps [a flake evaluation cache](https://nix.dev/manual/nix/2.35/command-ref/conf-file#conf-eval-cache), on by default, so we infer the 0.07 s restart is a warm figure. Fourth, the script fetches the newest nami and an unpinned Nix image, so a run today measures other versions.

We infer the ratios fit the mechanism. Search differs about 118 times. The install, where both tools download the same archives, differs about 2 times.

## Customisation: overlays and overrides against `extends`

nami has no overlays and no Nix language. Shio Labs' post says so: ["What Nix's overlays and overrides can express, nami mostly can't."](https://namios.dev/blog/nixpkgs-without-evaluating) What nami can do is rebuild a nixpkgs package with changes, using [`extends`](https://namios.dev/docs/nami/packages#change-a-nixpkgs-package) in a package file.

**Nix** changes the package set itself. [Overlays](https://nixos.org/manual/nixpkgs/stable/#chap-overlays) "extend and change Nixpkgs"; each is a Nix function that returns a set of packages. For one package, [`override`](https://nixos.org/manual/nixpkgs/stable/#sec-pkg-override) changes the arguments passed to its function, and [`overrideAttrs`](https://nixos.org/manual/nixpkgs/stable/#sec-pkg-overrideAttrs) "allows overriding the attribute set passed to a `stdenv.mkDerivation` call". We infer the reach from how store paths are computed: change a library in an overlay, and every package built on it evaluates to a new path. Nix also evaluates whichever nixpkgs revision you give it; the benchmark script [pins one by its Git revision](https://github.com/shiolabs/nami/blob/main/tests/bench/nami-vs-nix.sh).

**nami** has, in the post's words, ["nothing to program"](https://namios.dev/blog/nixpkgs-without-evaluating): a setup is "a file with a fixed set of keys". A package that `extends` a nixpkgs package starts from its build definition in the catalog. Its inputs keep their nixpkgs paths, so ["only the changed package is built"](https://namios.dev/docs/reference/how-it-works#building). A package file that changes the build ["can only rebuild the catalog's current version"](https://namios.dev/docs/nami/packages#set-up-the-program-with-its-package). [`replace`](https://namios.dev/docs/nami/packages#replace-a-library-everywhere) reaches further: it swaps a library inside dependent packages without rebuilding them. And nami follows the catalog: ["A fix that lands in nixpkgs reaches nami with the next catalog."](https://namios.dev/blog/nixpkgs-without-evaluating) The documentation says catalogs come ["once per nixpkgs release"](https://namios.dev/docs/reference/how-it-works#the-catalog) and gives no interval.

## Building what the cache lacks: any derivation against two named cases

Nix can build any derivation whose output it cannot download. nami builds two kinds of package on x86_64 Linux, and fewer on ARM and on a Mac.

**Nix** treats the cache as a way to skip a build it could run itself. Its expressions ["generally describe how to build a package from source"](https://nix.dev/manual/nix/2.35/#transparent-sourcebinary-deployment), and a binary cache lets Nix "automatically skip building from source". Given a store derivation, [`nix-store --realise`](https://nix.dev/manual/nix/2.35/command-ref/nix-store/realise#description) runs its builder for any path it cannot substitute.

**nami** builds in two named cases. Shio Labs' post lists what the cache lacks: unfree packages, those without a free licence, and ["software you package yourself"](https://namios.dev/blog/nixpkgs-without-evaluating). nami builds both on the machine with nixpkgs' own builder. "Builds run in bubblewrap, with only their inputs visible and no network, except for downloads with a known hash." For unfree packages, [the catalog carries the build definitions](https://namios.dev/docs/reference/how-it-works#building), and nami builds them at nixpkgs' paths. We infer that for these packages the catalog's signer vouches for the recipe as well as the name.

The limits are per platform. On [ARM Linux](https://namios.dev/docs/nami/install#install-on-arm-linux), a package without an ARM build in the cache is not installed, and unfree apps are built on x86_64 only. On [a Mac](https://namios.dev/docs/nami/install#install-on-a-mac), nami builds unfree apps and language-registry tools; other packages without a Mac build, and your own packages, are not installed. What nami does on x86_64 Linux with a free package the cache happens to lack is not described: we read the post's building section and the documentation's.

## Rollback: both switch one link

Nix [never overwrites a package in the store](https://nix.dev/manual/nix/2.35/#atomic-upgrades-and-rollbacks), and [neither does nami](https://namios.dev/docs/reference/how-it-works#the-store). Each moves one link, so an undo is a switch back.

**Nix** versions its profiles; a version is what the post calls a generation. [`nix profile rollback`](https://nix.dev/manual/nix/2.35/command-ref/new-cli/nix3-profile-rollback#description) "switches a profile to the most recent version older than the currently active version", or to a numbered one with `--to`. Each version link [is a root for the garbage collector](https://nix.dev/manual/nix/2.35/command-ref/new-cli/nix3-profile#filesystem-layout). We infer that old versions stay until you delete them.

**nami** keeps the design and renames it: ["Every `install`, `remove`, `apply` or `undo` makes a new one, which Nix calls a generation and nami calls a change."](https://namios.dev/blog/nixpkgs-without-evaluating) Switching is one atomic rename. [`nami undo`](https://namios.dev/docs/nami/changes#rollback) "restores the previous generation, the nami file and its `nami.lock`", and `nami undo 11` switches to any numbered one. The difference is retention. nami's clean-up [deletes generations at 30 days old](https://namios.dev/docs/nami/changes#garbage-collection), or at any age when free disk space is low. It keeps the current one and the 3 newest, unless you set `cleanup` otherwise.

## Platforms and status depend on the version

nami's platform list changed twice in the two days after its post, so check the version before the claim. Nix's list is two lines of its manual.

**Nix** 2.35.6 [lists its platforms](https://nix.dev/manual/nix/2.35/installation/supported-platforms#supported-platforms) as Linux (i686, x86_64, aarch64) and macOS (x86_64, aarch64). `nix search` and `nix profile add`, two commands the benchmark timed, each carry the warning ["This program is experimental and its interface is subject to change."](https://nix.dev/manual/nix/2.35/command-ref/new-cli/nix3-search)

**nami** was ["x86_64 Linux only, for now"](https://namios.dev/blog/nixpkgs-without-evaluating) in the post of 26 November 2026. [The changelog](https://github.com/shiolabs/nami/blob/main/CHANGELOG.md) moves on the next day, at 0.21.0: "nami runs on Macs as a preview, and on 64-bit ARM computers with Linux." At 0.22.4, on 28 November: "nami is no longer a preview on a Mac". The documentation now lists [Linux on x86_64 and ARM, and macOS 14 or newer](https://namios.dev/docs/reference/how-it-works#limits). The file format moved too: strict YAML at 0.22.7, then nami's own language at 0.40.0, on 26 December.

The measured 0.18.7 predates all of it. The changelog starts at 0.19.0 and says earlier versions "were alpha builds from before nami's code was public". At 0.41.1, the changelog's newest entry, dated 26 December, [the README](https://github.com/shiolabs/nami) still says: "nami is alpha software. Behaviour can change between releases."

## nami next to an installed Nix: one store, a one-way import

nami runs beside an installed Nix and uses its store, not a second one: ["If Nix is installed, its store is its own, and nami goes through it."](https://namios.dev/blog/nixpkgs-without-evaluating) `nami import` then converts a home-manager configuration, a `shell.nix`, a flake's dev shell or a `configuration.nix` into nami files.

**Sharing the store.** [Downloads use `nix-store --realise`](https://namios.dev/blog/nixpkgs-without-evaluating), "so Nix checks the signatures", and what nami builds goes to `nix-store --import`. Every path nami uses gets a garbage-collector root, so `nix-collect-garbage` leaves nami's apps alone. "The paths are the same byte for byte, so nothing is downloaded twice." One cost: nami does not [lock the store read-only when Nix is installed](https://namios.dev/docs/reference/how-it-works#read-only-store), because Nix writes to the same store.

**Importing.** [`nami import`](https://namios.dev/docs/nami/install#bring-your-nix-setup) "merges into the file and applies nothing"; you run `nami apply` next. It maps a flake dev shell and `flake.lock` to `project.nami` and `nami.lock`, and `overrideAttrs` to `extends`. Settings with no equivalent, "such as overlays or the bootloader", are listed at the end of the file. The post adds: ["Nix runs on your computer only for that, and for a tool from a repo's `flake.nix`."](https://namios.dev/blog/nixpkgs-without-evaluating)

The path runs one way. We found no export from nami files back to Nix in the post's "Next to Nix" section or in that documentation section.

## Trade-offs

Each cell summarises a section above, where its source is linked. Times and sizes are Nix 2.35.6 against nami 0.18.7, measured on 2026-11-19.

| Question | Nix | nami |
|---|---|---|
| Optimises for | Packages you can program | A lookup with nothing to evaluate |
| Name resolution | Evaluates nixpkgs on your machine | Looks the path up in a catalog evaluated once per nixpkgs release |
| Who you trust | cache.nixos.org's key for archives; your own evaluation for names | cache.nixos.org's key for archives; the catalog's ed25519 signer for names |
| Search all packages | 1.3 s (`nix search`, which evaluates) | 11 ms |
| New computer, three tools | 8.4 s | 4.3 s, catalog fetch included |
| Start a project's tools again | 0.07 s (third run) | 8 ms (third run) |
| What you install | 114 MB (Nix's closure) | 33 MB (one binary) |
| Customisation | Overlays, `override`, `overrideAttrs`, any nixpkgs revision | Fixed keys; `extends` and `replace`; fixes wait for a catalog |
| Building what the cache lacks | Runs a derivation's builder for any path it cannot substitute | Unfree and your own packages on x86_64 Linux; fewer on ARM and Mac |
| Rollback | Versioned profile; `nix profile rollback` | `nami undo`; generations pruned at 30 days by default |
| Platforms | Linux (i686, x86_64, aarch64), macOS (x86_64, aarch64) at 2.35.6 | x86_64 Linux at the post; ARM Linux and Mac preview from 0.21.0; Mac out of preview at 0.22.4 |
| Status | Timed `nix` commands marked experimental | Alpha at 0.41.1 |
| Both on one machine | Owns the store | Goes through Nix's store; one-way import |

## When to use nami instead of Nix, and when to keep Nix

Everything in this section is our inference from the facts above, except Shio Labs' own case for nami, which we cite.

**Reach for Nix when** the package set is yours to change: an overlay, an override that must reach every dependant, a nixpkgs revision you pick, or a package the cache lacks on your platform. You pay for evaluation on every machine: 1.3 s a search on Nix 2.35.6, in the one benchmark we have. You have outgrown it when every machine installs only stock packages and still evaluates nixpkgs to reach the answer the last machine reached.

**Reach for nami when** you want what its post argues for: one file that describes a computer, with changes you can undo, [on the distribution you already run and without learning the Nix language](https://namios.dev/blog/nixpkgs-without-evaluating). That means stock packages, a few `extends` files, and x86_64 Linux first. You accept a catalog signer, alpha software and fixes that wait for a catalog. The flip point is our estimate, not Shio Labs': the first library you must change for everything built on it, or the first fix that cannot wait for a catalog. You have outgrown nami when you keep adding package files to work around it.

Having both widens the choice. The two tools write the same paths into one store, so you can decide per machine: Nix where packages are authored, nami where they are only installed. Before you decide on speed, run the benchmark script on your own hardware, against today's versions.

## Sources

- Shio Labs, [How nami installs from nixpkgs without evaluating Nix](https://namios.dev/blog/nixpkgs-without-evaluating), namios.dev blog, 26 November 2026.
- nami documentation, [How it works](https://namios.dev/docs/reference/how-it-works): the catalog, the signature, channels and pins, the store, read-only store, downloading, building, limits.
- nami documentation, [Install nami](https://namios.dev/docs/nami/install) (ARM Linux, Mac, "Bring your Nix setup"), [Custom packages](https://namios.dev/docs/nami/packages) and [Generations and rollback](https://namios.dev/docs/nami/changes).
- shiolabs/nami repository (MIT), read 26 December 2026: [README](https://github.com/shiolabs/nami), [`SECURITY.md`](https://github.com/shiolabs/nami/blob/main/SECURITY.md), [`CHANGELOG.md`](https://github.com/shiolabs/nami/blob/main/CHANGELOG.md) (0.19.0 to 0.41.1) and [`tests/bench/nami-vs-nix.sh`](https://github.com/shiolabs/nami/blob/main/tests/bench/nami-vs-nix.sh).
- [Nix 2.35.6 Reference Manual](https://nix.dev/manual/nix/2.35/): Introduction; Nix Language; Input-addressing derivation outputs; Glossary; `nix.conf`; `.narinfo` Format; `nix search`, `nix profile`, `nix profile rollback`, `nix-store --realise`; Supported Platforms.
- [Nixpkgs Reference Manual](https://nixos.org/manual/nixpkgs/stable/), chapters Overlays and Overriding.
