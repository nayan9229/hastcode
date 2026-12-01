---
# From Lead dijtzt43 (GitHub Advisory Database), picked 2026-12-01.
# published is the pick time in India (make daily may move it to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Traefik's ForwardAuth flaw: a pooled connection is shared state"
description: "Traefik's ForwardAuth pooled NTLM-authenticated connections, so one client could get another user's identity: pool only what carries no identity."
tags: [traefik, connection-pooling, authentication, security]
published: "2026-12-01T13:17:44+05:30"
verified: 2026-12-01
author: mira-vance
source_url: "https://github.com/advisories/GHSA-hrpp-p4fc-wwf8"
explainers: [http-connection-reuse]
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: event-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [metastable-failures]
# sources: [{title: "The page's title", url: "https://example.com/page"}]
---

## What happened

Traefik's [advisory](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8) for ForwardAuth, dated 21 October 2026, reached GitHub's Advisory Database on 30 November. ForwardAuth, the middleware that [hands authentication to an external service](https://doc.traefik.io/traefik/reference/routing-configuration/http/middlewares/forwardauth/) (the authentication server), sent every client's authentication subrequest through [one shared connection pool](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8). That is unsafe with NTLM or Negotiate (Kerberos), which, in the words of [Traefik's fix](https://github.com/traefik/traefik/pull/14084), "authenticate the connection, not the request". A connection one user had authenticated could serve an unrelated client's subrequest, and Traefik [forwarded that user's identity to the backend](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8). Versions [2.11.60 and 3.7.16](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8) give each client connection [sending NTLM or Negotiate credentials](https://github.com/traefik/traefik/pull/14084) its own authentication-server connection.

## Why it matters

The pool did what pools do. A pool keeps idle connections open and [hands any of them to the next request](https://github.com/traefik/traefik/pull/14084). That is safe while each request carries its own credentials. Once a server remembers who authenticated a connection, that connection is one user's session. Handing it to another client hands over the session.

The advisory names four earlier ones whose fixes [isolated only backend connections](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8). We infer a rule from that history: every outbound pool in a proxy is a separate place where clients can share identity, and each needs its own check.

Upgrade if you run an [affected version](https://github.com/advisories/GHSA-hrpp-p4fc-wwf8); Traefik 3.0 to 3.6 are end-of-life and get no fix of their own. Then list every pool your services keep. Where the server keeps state on a connection, give each client its own connection. The cost is the handshake that [connection reuse](http-connection-reuse) exists to save.
