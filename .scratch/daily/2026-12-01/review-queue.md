# Daily review queue, 2026-12-01

Drafted by `make daily` (ADR-0009). Every Piece is `draft: true` and unverified. First tick each draft's self-edit boxes while you read it, before you verify ([the checklist](../../../docs/editorial/self-edit-checklist.md)): they check the writing, not the facts, and the self-edit does not replace verification. Then verify every claim against its Source, then `make release` (ADR-0012): it sets `verified:`, removes `draft: true` and keeps each Publication Day. Ticked self-edit boxes never stand in for `verified:`. When you finish a draft, replace the `__` in its `Minutes spent: __` line with the whole minutes you spent on it, reading and checking included (Phase 0, ADR-0015; `make minutes` totals them). The Minutes spent line only logs your time: it never stands in for `verified:`.

## Run 20261201-074213

### Traefik's ForwardAuth flaw: a pooled connection is shared state

`content/briefs/traefik-forwardauth-connection-reuse.md` · brief · 247 words · fact-checker: 21 claims checked, 5 fixed, 0 removed

**Publish within 72 hours of the Lead's date**, with or after its Explainer: http-connection-reuse

**Drafter asks you to check:**
- [ ] 72-hour window: the advisory page shows "Published Oct 21, 2026" (by mmatur, on traefik/traefik) and "Published to the GitHub Advisory Database Nov 30, 2026"; the Lead's queue date is 2026-11-30T23:26:38Z. The guide counts a page updated in place from its first post. Decide whether the event date is 21 October (outside the window) or 30 November. The draft states both dates in its first sentence.
- [ ] Bulletin or Brief (ADR-0015): leads.json marks this Lead kind "bulletin", beat "security", with brief_ok and bulletin_ok both true, and the advisory says users "must upgrade". Drafted as a Brief per the pick; confirm that is the right kind.
- [ ] Word count is my hand count (247 of 250, headings included); check-page.sh does not print it, but brief-length did not fire. Any word added in review may tip it over.
- [ ] I did not read the advisory text myself: the fetch agent returned short quotes (under 125 characters each) and paraphrase, not the full text. Read the Summary in full against every sentence of "What happened".
- [ ] Quote (the only one): "authenticate the connection, not the request", credited to Traefik's fix, PR #14084 (https://github.com/traefik/traefik/pull/14084). The PR's sentence is "NTLM and Kerberos authenticate the connection, not the request." The draft's subject is "NTLM or Negotiate (Kerberos)"; check the wording and that crediting it as "Traefik's fix" is fair (PR opened by juliens, merged into v2.11 on Oct 19, 2026).
- [ ] Dates carry no time zone: the advisory and release pages show dates only, so the draft gives none, though the guide asks for UTC.
- [ ] "one shared connection pool": advisory wording reported as "sends its authentication subrequests through a connection pool shared by every client of the middleware".
- [ ] "A connection one user had authenticated could serve an unrelated client's subrequest, and Traefik forwarded that user's identity to the backend": advisory reported as saying an auth-server connection already authenticated by one user can be reused for the subrequest of an unrelated client, whose success response carries the victim's identity, "which Traefik forwards to the backend through authResponseHeaders". The draft does not name authResponseHeaders.
- [ ] Versions: patched 2.11.60 and 3.7.16. The Advisory Database lists affected as < 2.11.60 and < 3.7.16; the repo advisory lists <= v2.11.59 and >= v3.0.0, <= v3.7.15.
- [ ] "isolate authentication-server connections per frontend (client) connection": advisory says "the fix applies the same per-frontend-connection isolation to the authentication server". "(client)" is my gloss, taken from the PR's "a dedicated connection to the auth server for each client connection sending an NTLM or Negotiate credential"; the draft does not say the isolation applies only to connections sending such a credential.
- [ ] "The advisory names four earlier ones whose fixes isolated connection-bound authentication on the backend proxy paths only": check the count (GHSA-53qr-784g-cj35, GHSA-qqjf-53cj-pwvv, GHSA-cw35-4q88-3rmp, GHSA-qm9f-w54v-q2qh) and that the advisory calls this one "a distinct issue" from them.
- [ ] "Traefik 3.0 to 3.6 are end-of-life and get no fix of their own": advisory reported as "Traefik v3.0 through v3.6 are end-of-life and are also affected", "they will not receive a fix on their own line", users "must upgrade to v2.11.60 or v3.7.16".
- [ ] ForwardAuth definition, "delegates authentication to an external service", is from doc.traefik.io (the page's edit link points at the v3.8 docs branch). "(the authentication server)" is my bracketed synonym tying the docs' term to the advisory's.
- [ ] Inference, labelled "We infer": every outbound pool in a proxy is a separate place where clients can share identity, and each needs its own check. No Source states this.
- [ ] Unlabelled analysis in "Why it matters" that no Source states: a pool hands any idle connection to the next request; that is safe while each request carries its own credentials; a connection the server has authenticated is one user's session. Confirm you are content to leave these without "we infer".
- [ ] "The cost is the handshake that connection reuse exists to save": rests on the linked Explainer (http-connection-reuse: "Reuse exists because a new connection is expensive"), not on the advisory. Neither the advisory nor the PR states a performance cost for the fix.
- [ ] Left out because the draft had no room, all in the Source: severity High, CVSS v4 7.0, CWE-488, no CVE assigned, reporter credit (mosafariuk), the IIS Windows Authentication example, and that in v3.7 the same applies to the Kubernetes Ingress NGINX auth-url annotation (PR #14091, which I did not fetch).
- [ ] No workaround is stated in the advisory, and neither the advisory nor the PR says whether the fix needs a configuration option; the draft says only "upgrade".
- [ ] Tags are my choice: traefik, connection-pooling, authentication, security. The sources: frontmatter is left commented out; the PR and the Traefik docs page are linked inline only.

**Fact-checker could not confirm:**
- [ ] 72-hour window, Author's call: Lead queue date 2026-11-30T23:26:38Z (age 8.3 h at pick) is inside the window by the guide's letter ("counted from the Lead's date in the queue"). But repo advisory published Oct 21, 2026 and fix releases v2.11.60 / v3.7.16 show "released this 20 Oct"; only the Advisory Database entry is new (Published / Reviewed / Last updated Nov 30, 2026). If the "first post" rule for pages updated in place applies, event is about six weeks old and Lead is not a Brief. Draft states both dates openly. No TODO(author) line added: it would push the body past 250 words.
- [ ] Kind, Author's call (ADR-0015): leads.json marks Lead kind "bulletin", beat "security", brief_ok and bulletin_ok both true; advisory says users "must upgrade" (Bulletin trigger), pick says Brief (architecture lesson with live Explainer). Brief is defensible; not changed.
- [ ] Time zone: advisory and release pages show dates only (Oct 21, 2026; Nov 30, 2026), no time or zone. Guide asks for UTC; draft gives bare dates. Cannot confirm the dates are UTC days.
- [ ] Full advisory text not read verbatim by me: fetch tool caps quotes at 125 characters. Checked through short exact quotes plus a sentence-by-sentence paraphrase of the 4-sentence Summary and the distinct-issue paragraph. Author should read the Summary in full against "What happened".
- [ ] Unlabelled analysis in Why it matters para 1, no Source states it: "That is safe while each request carries its own credentials", "Once a server remembers who authenticated a connection, that connection is one user's session", "Handing it to another client hands over the session". Left as HastCode analysis, no "we infer"; they follow from the PR's quoted sentence but are our generalisation.
- [ ] "The cost is the handshake that connection reuse exists to save": supported only by the linked Explainer ("Reuse exists because a new connection is expensive"; reused connection "skips the handshake entirely"). Neither advisory nor PR description states a cost for the fix. Reads as general advice about the Reader's pools, not a claim about Traefik's fix.
- [ ] Fix scope for the 3.x line rests on PR #14084 (merged into v2.11 on Oct 19, 2026 by traefiker, author juliens), which v3.7.16 release notes also list. PR #14091 (v3.7, ForwardAuth plus ingress-nginx auth-url) was not fetched.
- [ ] Quote credit "Traefik's fix": sentence is verbatim from PR #14084 Motivation ("NTLM and Kerberos authenticate the connection, not the request."), PR listed in both release notes under advisory GHSA-hrpp-p4fc-wwf8. Fair, but PR's subject is "NTLM and Kerberos"; draft's is "NTLM or Negotiate (Kerberos)" (advisory: NTLM or SPNEGO/Kerberos "Negotiate", introduced with "such as", so examples not a full list).
- [ ] Description says "pooled NTLM-authenticated connections": true but narrower than advisory (any connection-bound scheme, NTLM and Negotiate as examples). Left.
- [ ] Omitted but in Source, Author may want one: attacker is "an unauthenticated client on a separate frontend connection" who can "access the backend as that user"; v2 line also affected (< 2.11.60); severity High, CVSS v4 7.0, CWE-488, no CVE; IIS Windows Authentication example; v3.7 Kubernetes Ingress NGINX auth-url also affected; no workaround stated; reporter mosafariuk.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Nothing comes before "What happened".
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: The whole Brief is 250 words at most, headings included (`brief-length`); cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________ ("Why it matters" is the contribution: our own analysis, never the Source restated.)
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Description: "so one client got another user's identity" -> "could get". Advisory says a connection "can be reused" and a client "can then receive" the victim's identity; it reports no actual occurrence. Description now 145 chars.
- Fixed: What happened, fix sentence: "isolate authentication-server connections per frontend (client) connection" overstated scope. PR #14084 says dedicated auth-server connection only "for each client connection sending an NTLM or Negotiate credential". Now: "give each client connection sending NTLM or Negotiate credentials its own authentication-server connection", scope linked to PR #14084, versions still linked to advisory.
- Fixed: Why it matters, para 2: link text "isolated connection-bound authentication on the backend proxy paths only" was 10 words verbatim from advisory without quotation marks (second, unmarked quote; guide allows one). Reworded to own words: "isolated only backend connections". Count (four GHSA IDs) and "distinct issue" confirmed.
- Fixed: What happened: "delegates authentication to an external service" was verbatim from Traefik docs opening sentence, unquoted. Reworded to "hands authentication to an external service"; link kept.
- Fixed: Why it matters, para 1: unlinked claim "hands any of them to the next request" now linked to PR #14084 ("With a shared connection pool, the requests of one client connection can be sent on any connection to the auth server"). No words added.

</details>

### Known-local ULAs: how RFC 10076 ranks local IPv6 above IPv4

`content/explainers/apis-networking/ipv6-ula-address-selection.md` · concept · 2500 words · fact-checker: 96 claims checked, 17 fixed, 1 removed

**Drafter asks you to check:**
- [ ] Research limit: the fetch tool returned RFC text only as short quotes (125 characters or fewer) plus paraphrase, never the full text. Every quoted phrase in the draft was reported as exact by the fetch agent, but please check each against the RFC page; paraphrased claims rest on the agent's summary.
- [ ] Hook quote context: 'not a viable option for dual-stack networking transition planning' (RFC 10076 Section 1.1). Confirm the sentence around it is not conditional in a way that the draft's 'As a result, its authors write, using ULAs is ...' overstates.
- [ ] RFC 6724 default table: 'nine-row' count and values (fc00::/7 = 3/13, ::ffff:0:0/96 = 35/4, 2002::/16 = 30/2, 2001::/32 = 5/5) came from a transcription; check against Section 2.1.
- [ ] RFC 10076 Table 1: values 45/14, 40/1, 30/13, 20/4, 5/2, 5/5 and 'three rows changed, one added'. The RFC prints the new row as '$known_local/4x' with a footnote 'length /40 or longer'; the draft's table labels it 'Known-local prefix, /40 or longer'. The draft's 'Matches' column (Loopback, GUAs included, IPv4, 6to4, Teredo) is our gloss; RFC 10076 calls ::ffff:0:0/96 'legacy IPv4'.
- [ ] Editor's angle said collision risk 'for /40 to /47'. The RFC's words are 'from /48 to /40 in length' and 'shorter prefixes have a lower chance to be globally unique'; it gives no figure. The draft's '32 of those 40 bits' and '256 Global IDs' are our arithmetic, marked 'we infer'.
- [ ] RFC 4193 Section 3.2.3: the 4.54*10^-05 figure is for 10,000 'Connections' (N = interconnected Global IDs) with a 40-bit Global ID. Check the draft's wording 'among 10,000 interconnected Global IDs'.
- [ ] Worked example (RFC 10076 Section 5.3): hosts A, B, C, addresses, labels 14/14 and 1/1, precedence 45 vs 40. The RFC does not cite rule numbers; the draft maps them to RFC 6724 destination Rules 5 and 6 and says 'we infer'. Section 5.4 has no worked example; the IPv4 '4 and 4, precedence 20, sorts last' line extends it from the table.
- [ ] The old-table walk in 'Why RFC 6724 ranked every ULA last' (13 = 13, 4 = 4, 35 beats 3) is our derivation, marked 'we infer'; only the result is stated by RFC 10076 Section 1.1.
- [ ] RFC 4861 Section 4.6.2 (PIO) was NOT retrieved verbatim. The draft says only 'A PIO announces a prefix used on the link'. Check that wording and the anchor.
- [ ] Section 3.3 learning rules: paraphrased from the agent's summary (RIO preferred and overrides PIO; PIO assumed /48 regardless of flags; non-SLAAC interface addresses assumed /48; removal when invalid; default on). The SNAC quote 'SNAC-generated ULAs can only work on a single link' sits in rule 5 (addresses derived from SNAC PIOs), while the draft attaches it to ignoring SNAC RAs generally (rule 1).
- [ ] 17-RIO limit: exact sentence and 'arbitrary bound' are from RFC 4191 Section 4; 'unlikely to impact most networks' and 'may wish to use a shorter prefix' from RFC 10076 Section 3.3. 'announce one RIO that covers many /48s' is our reading of 'to overcome the issue with the number of RIOs an RA can carry'.
- [ ] Rule 5.5: RFC 10076 Section 3.2 has no uppercase MUST; the draft quotes Section 12's 'Changed Rule 5.5 to a MUST support.' Check that quote and the #section-12 anchor. The RFC 6724 quote 'allows better connectivity in the presence of BCP 38' is cut before '[RFC2827] ingress filtering and egress filtering'.
- [ ] RFC 4191 Section 3.1: 'ignore all Route Information Options' is said of Type B hosts (Type A ignores them too). The follow-on sentence about such hosts learning only /48s is ours, marked 'we infer'.
- [ ] 'The slowest cost' section: the updated-host/old-host example is ours ('we infer'). The sentence on operators expecting ULAs and finding private IPv4 paraphrases Security Considerations (Section 10) but carries no link of its own beyond the Section 10 link in the previous sentence. The DHCPv6 option (RFC 7078) and OT equipment claims paraphrase Section 8.
- [ ] OS documentation: gai.conf(5) footer 'Linux man-pages 6.19 2026-02-08', cites RFC 3484, IPv4 precedence 10, glibc label fc00::/7 = 6; ip-addrlabel(8) quote; ip6addrctl(8) quote and RFC 6724 citation; Microsoft page 'implement RFC 3484 and use a prefix table' and the netsh command. The sentence linking these pages to RFC 10076's 'exhibiting behavior defined in [RFC3484] or other behavior' is ours ('we infer'). Microsoft page title in Sources was not confirmed: check it.
- [ ] Fly.io claim (every Machine numbered under an fdaa unique local prefix) was not re-fetched this session; it reuses the Source already cited in the live fly-io-6pn-routing Case Study. related: [fly-io-6pn-routing] was added to the frontmatter.
- [ ] Anchors: all RFC links use https://www.rfc-editor.org/rfc/rfcNNNN.html#section-X (and #appendix-B for RFC 6724). The #section form was confirmed for RFC 10076 and RFC 4193; check #appendix-B, RFC 6724 #section-10.6, RFC 3484 #section-2.1 and RFC 7526 #section-4 resolve.
- [ ] RFC 10076 Section 3.3 says known-local prefixes 'under fc00::/8 is currently not defined'; the draft covers this only by scoping everything to fd00::/8. The fd00::/8 = 'locally assigned' reading follows RFC 4193's L bit, which does not name fd00::/8 itself.
- [ ] Closing claims ('the host can work out what is local with no per-machine configuration', 'internal services ... will talk over IPv6') are our synthesis, not a Source's words.
- [ ] Dates and authors in Sources: RFC 6724 Sep 2012; RFC 3484 Feb 2003 (R. Draves); RFC 4193 Oct 2005; RFC 4191 Nov 2005; RFC 8028 Nov 2016; RFC 7526 May 2015 (B. Carpenter is listed as editor); RFC 10075 Oct 2026 (J. Hui); RFC 4861 is listed without authors or date.

**Fact-checker could not confirm:**
- [ ] RFC 4861 Section 4.6.2 was not read verbatim: the page is 248 KB and the fetch tool truncates at about 40 KB. Two fetches returned only a summary giving 'The Prefix Information option provide hosts with on-link prefixes and prefixes for Address Autoconfiguration'. The draft's PIO sentence follows that; the Author should open the section.
- [ ] HTML anchors could not be inspected as raw ids (the fetch tool converts to Markdown). Section numbers and titles exist for every anchor used (RFC 6724 #section-2, #section-2.1, #section-5, #section-6, #section-10.6, #appendix-B; RFC 10076 #section-1 to #section-12; RFC 4193 #section-3.1, #section-3.2, #section-3.2.3, #section-4.3, #section-4.4; RFC 4191 #section-2.2, #section-3.1, #section-4; RFC 8028 #section-3.3; RFC 3484 #section-2.1; RFC 7526 #section-4; Fly.io #6pn-addresses-in-detail). Click each on the Preview.
- [ ] Microsoft page title: the fetch returned 'Configure IPv6 for advanced users - Windows Server | Microsoft Learn' as title and heading; the rendered H1 may differ. Check in a browser.
- [ ] 'three rows changed, one added' is our count from Table 1's markers; RFC 10076 prints no count.
- [ ] RFC 4193 link for 'pseudo-random 40-bit Global ID ... /48 prefix' points at #section-3.2, which says pseudo-random only; 40 bits is in Section 3.1 and /48 in Section 3.1.1. Left as is.
- [ ] Hook sentence 'A dual-stack host with a ULA and an IPv4 address, talking to a server that had both, chose IPv4' is our concrete restatement of Section 1.1's 'IPv4-IPv4 address pairs are favored over IPv6 ULA-ULA address pairs'; it has no link of its own (links to Section 1.1 sit either side).
- [ ] 'An IPv4 pair ... sorts last' links Section 5.4, which only says known-local ULA pairs beat IPv4 pairs; GUA over IPv4 is Section 5.1, and 4/4 and 20 come from Table 1.
- [ ] The SNAC quote 'SNAC-generated ULAs can only work on a single link' is verbatim but sits in rule 5 (addresses built from SNAC PIOs); the draft places it after the rule 1 sentence with 'The RFC notes that'. Left as is.
- [ ] TL;DR bullet 5 'some operating systems still behave as its 2003 predecessor specified' drops the RFC's 'or other behavior'.
- [ ] Advice lines with no Source: 'write filters for both address families' (Section 10 says nothing on filters), 'Have routers announce the site's ULA prefixes as RIOs of /40 to /48', and the closing synthesis. They are our advice, not marked 'we infer'.
- [ ] Quotes were confirmed as fragments of 125 characters or fewer by the fetch agents, not by reading whole RFC pages in one view; the fetch tool caps quotes at that length.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Hook quote overstated: RFC 10076 Section 1.1 sentence continues with a list and ends 'with the expectation that IPv6 will be preferred by default'. Added 'where IPv6 is expected to be preferred by default' after the quote.
- Fixed: TL;DR bullet 4: 'A ULA the host has not learned still loses to IPv4' was too broad and unlinked (general fc00::/7 now has precedence 30, above IPv4's 20). Now 'A ULA destination outside the prefixes a host learned still loses to IPv4', linked to Section 6.1.
- Fixed: H2 'Why RFC 6724 ranked every ULA last' was wrong: three rows sit at precedence 1, below the ULA row's 3. Now 'Why RFC 6724 ranked every ULA below IPv4'.
- Fixed: 'The RFC gives the reasons, not the rule numbers' was wrong for the RFC as a whole (Sections 5.5 and 6.1 cite RFC 6724 Rule 5). Now 'The example gives the reasons'.
- Fixed: Interface-address rule: RFC 10076 Section 3.3 rule 5 covers all ULA interface addresses in fd00::/8, 'particularly ones not created by SLAAC', not only non-SLAAC ones. Reworded.
- Fixed: Removal rule: Section 3.3 rule 7 also covers a removed interface address and requires no covering RIO or PIO. Reworded.
- Fixed: RIO override: the RFC says RIOs 'should override other conflicting information', not a flat override. Reworded.
- Fixed: Aggregation: 'announce one RIO that covers many /48s' was stated as the RFC's. Now the RFC's reason (the number of RIOs an RA can carry) plus 'We infer the method: one shorter RIO covers many /48s.'
- Fixed: Wrong anchor: 'makes no comment or recommendation on how ULAs are used' sits in Section 1, not 1.1. Link changed to #section-1.
- Fixed: Section 6.3 speaks of transport layer timeouts (TCP hard errors as an example): 'a TCP timeout' changed to 'a transport-layer timeout'.
- Fixed: Section 8: 'No widely deployed mechanism ... few implementations' changed to the RFC's sense: 'No deployed network mechanism ... few if any implementations'.
- Fixed: Section 10 paraphrase tightened to the RFC's words: an operator who expects ULAs to be used when private IPv4 addresses are used instead (the RFC does not say 'internal traffic').
- Fixed: PIO wording changed from 'a prefix used on the link' to 'an on-link prefix or one for address autoconfiguration' (RFC 4861 Section 4.6.2).
- Fixed: Fly.io wording: the docs say each Machine is assigned a /112 6PN subnet whose first 16 bits are 'fdaa', labelled 'ULA prefix'. Changed 'numbers every Machine under an fdaa unique local prefix' to 'gives every Machine a subnet under an fdaa ULA prefix'.
- Fixed: Sources: Microsoft page title 'Guidance for configuring IPv6 in Windows for advanced users' is not on the page; changed to 'Configure IPv6 for advanced users'.
- Fixed: Sources: RFC 4861 given its authors and date (T. Narten, E. Nordmark, W. Simpson, H. Soliman, September 2007), confirmed from the RFC header.
- Fixed: Unlinked claim 'RFC 4193 defined ULAs in October 2005' now links RFC 4193.
- Removed: 'It happens anyway.' (remote ULAs in DNS answers): no Source says it. Following sentence changed to 'The labels handle that case.'

</details>

### Suffix decoding: speculative decoding with no draft model

`content/explainers/ai-ml-systems/suffix-decoding.md` · concept · 2903 words · fact-checker: 92 claims checked, 14 fixed, 3 removed

**Fills Gap Day 2026-11-29** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] All quotes were relayed by a fetch agent as short fragments, not read by the drafter on the page: check each word for word. Lead: "Drafts never change the output distribution, but how many are accepted shows up in decode speed." Paper abstract: "a novel method that utilizes efficient suffix trees to cache long token sequences from prompts and previous outputs" and "speedups of up to 5.3×". Paper body (html v3): "accepting tokens up to the first discrepancy and discarding the rest", "a global tree for the previously generated outputs, and a separate per-request tree for the current ongoing inference request", "outperformed by EAGLE-2/3 and Token Recycling". vLLM docs: "generates draft tokens by pattern-matching on the last generated tokens" (the sentence starts "Like n-gram, Suffix Decoding ..."), "holds responses from all requests, whatever their `cache_salt` or LoRA adapter" (page wording begins "The corpus holds ..."), "Seeded sampling isn't reproducible with suffix decoding.", "both the request's own prompt and output and the responses of previous requests", "theoretically lossless up to the precision limits of hardware numerics". MRV2 design doc: "assumes the core model execution loop is a CUDA stream with no CPU synchronization points".
- [ ] Lead anchors (#suffix-decoding-in-one-paragraph, #why-a-new-implementation, #architecture, #design-trade-offs, #performance, #how-to-use-it) come from the page's table of contents as reported by the fetch agent: confirm each resolves. The architecture items and trade-off items are bold run-in paragraphs with no anchors of their own.
- [ ] 1.937 is labelled "Mean tokens per step" in the Lead's table; the editor's angle called it accepted tokens a step. The draft keeps the Source's label. The Lead does not define the metric or give a no-speculation row; the draft says "we infer the floor is 1.0".
- [ ] 0.286 (1.937 - 1.651) and 0.019 (1.956 - 1.937) are our arithmetic from the Lead's table; the Lead itself says the index costs about 1% of acceptance. The hook's "cut throughput by about a third" is our reading of 0.65x.
- [ ] Online ratios used throughout are the Lead's table for Qwen2.5-7B: default 1.49 / 1.37 / 0.84 / 0.65, adaptive 1.45 / 1.44 / 1.35 / 1.22, Arctic v0.33.0 1.32 / 1.37 / 1.24 / 1.09 at concurrency 1 / 8 / 32 / 64. The PR's pre-merge numbers differ slightly (for example 0.87x at 32, 0.58 ms ingestion, TTFT 125 ms); the draft uses the blog's.
- [ ] The Lead does not state why the default config falls below 1.0x online. It only says verifying every slot loses throughput from roughly 32 concurrent requests up. The draft's reason (draft slots take room another request's token could use) is marked "we infer".
- [ ] Seeded test, 0 of 4 matching against 4 of 4 without speculation and 4 of 4 with corpus 0 and adaptive verification off: from PR #60339's description (fp32, request sent alone twice), not from the blog. Confirm the figures and that the PR description still reads that way after merge.
- [ ] Paper: the abstract says "up to 5.3×" while the body calls 5.3x a mean speedup on AgenticSQL; the draft quotes the abstract. "Llama-3.1-8B-Instruct, one H100, batch size 1" is from the Figure 4 caption as relayed: confirm it applies to the SQL agent workload. Body facts link https://arxiv.org/html/2411.04975v3 (the fetch of that page was truncated at about 40k of 92k characters). "NeurIPS 2025 spotlight" is from the arXiv comments field. Author affiliations were left out because the header text came back garbled.
- [ ] "A Triton kernel" for the own-history match is the blog's wording; the PR description says only "Same kernel layout as ngram_gpu". "FlashAttention 3 on Hopper does; FlashAttention 2 on earlier GPUs does not" is in the blog only.
- [ ] The draft says the old path "ran only on the V1 model runner" and that v0.34.0 removed V1 (release notes: "Model Runner V1 is gone."). The release page shows "16 Nov" without a year; the hook says the speculator "ships in vLLM v0.34.0" and dates only the blog post (30 November 2026).
- [ ] Six sentences say "we infer": the 1.0 floor; the batch-size-1 caution linking the paper's setup to the 0.65x result; the busy-GPU reason; the timing side channel across tenants on a shared corpus; that a model-based speculator can guess text nobody has written; the rule to give seeded replay or audit deployments their own config. Each is ours, not a Source's: keep, soften or cut.
- [ ] `cache_salt` and LoRA adapter appear inside the docs quote and are not defined in the draft; no fetched Source defined `cache_salt`. Add a definition from vLLM's docs or cut the terms. Short glosses written without a Source link: suffix tree, CUDA graphs, greedy decoding, tensor parallelism and ranks, Hopper as NVIDIA's GPU generation.
- [ ] The DSpark sentence ("carries weights and its own per-request cache") rests on our live Explainer /ai-ml-systems/decode-context-parallelism/, not on a Source cited in this Piece: confirm that is acceptable or add the vLLM Mistral Large 4 post to Sources.
- [ ] vLLM docs pages are "latest developer preview" and can change; the suffix page's footer read 7 November 2026 and the parent page's 22 November 2026. The Arctic Inference README mentions suffix decoding only in a feature table; "open-source vLLM plugin" is its own description.
- [ ] Diagram: redrawn from the Lead's architecture items; the Lead has its own figure (a throughput chart, plus a lookup figure the fetch agent could not see). Confirm the diagram matches the mechanism and decide whether to link the Lead's figure beside ours. Code: the Lead's CLI and Python examples are described inline (option names only), not reproduced as a block.

**Fact-checker could not confirm:**
- [ ] DATE CLASH, Author's field: frontmatter published/reviewed is 2026-11-29, but the hook says the vLLM post came out on 30 November 2026 (confirmed: "November 30, 2026"). The page would be dated a day before the post it reports. I did not touch the dates.
- [ ] All Sources were read through a fetch agent with a 125-character quote cap (curl and gh were blocked). Short quotes were confirmed word for word. Three longer ones were confirmed only as consecutive fragments: the abstract quote ("...a novel method that" + "utilizes efficient suffix trees to cache long token sequences from prompts and previous outputs"), the two-tree quote, and the MRV2 quote.
- [ ] Hook hardware: "NVIDIA L4 GPUs, one GPU per run; Qwen2.5-7B-Instruct" is a Performance bullet placed before the offline tables. The online table's caption says only "vllm serve + vllm bench serve, Qwen2.5-7B, after a warm-up". The post does not state the attention backend of each online row.
- [ ] "Accepted tokens join the request's history" (diagram and Verify step): the post says each request's token history (prompt and output) lives on the GPU but does not describe how accepted tokens are written. Implied, not stated.
- [ ] The post's tie on the camera-frame workload is "1.02x in absolute terms"; it does not name the two implementations or what 1.02x compares.
- [ ] Paper: abstract says "speedups of up to 5.3x"; body says "a mean speedup of 5.3x over vanilla decoding" on AgenticSQL. Draft quotes the abstract. The Figure 4 caption ("Llama-3.1-8B-Instruct on a single H100 GPU with batch size 1") covers Spec-Bench, AgenticSQL and SWE-Bench; section 4.1 says the machine was a p5.48xlarge with 8 H100s.
- [ ] "A GPU kernel written in Triton": the post says "A Triton kernel"; the PR says only "Same kernel layout as ngram_gpu".
- [ ] The six blog anchors were confirmed from the page's table-of-contents links; heading ids were not visible. The prefix-caching doc's cache_salt text sits under a bold line, "Cache Isolation for Security", with no confirmable anchor, so the link is to the page.
- [ ] "LoRA adapter" is still undefined (it appears only inside the docs quote). Glosses with no Source link remain: suffix tree, CUDA graphs, greedy decoding, Hopper as NVIDIA's GPU generation.
- [ ] Seven sentences are marked "we infer" and are ours, not a Source's: the 1.0 floor, document = one response (new), the batch-size-1 caution, the busy-GPU reason, the timing side channel across tenants, a model guessing unwritten text, and the seeded-replay rule. The post says only that "Verifying filler slots costs compute".
- [ ] PR #60339's seeded test (0/4, 4/4 without speculation, 4/4 with corpus 0 and adaptive verification off, fp32, sent alone twice) is confirmed in the merged description. The description does not say "at defaults", and neither does the draft. Its throughput figures differ from the blog's; the draft uses the blog's.
- [ ] vLLM docs pages are the "latest developer preview" and can change: footers read 7 November 2026 (suffix), 22 November 2026 (speculative decoding), 11 August 2026 (MRV2), 23 June 2026 (prefix caching).
- [ ] The Mistral Large 4 post's title and date in Sources are taken from our verified Explainer; the DSpark facts were confirmed on the page.
- [ ] The Lead's architecture figure is a plain-text block, and its only image is a throughput chart. No separate figure link was added beside our diagram; the walk-through already links #architecture. The diagram matches the post's steps.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Hook: "One option, adaptive verification, turned that 0.65 into 1.22" -> "With one option, adaptive verification, the figure was 1.22". The two ratios have different baselines (the post: ratios are against no speculation on the same attention backend; adaptive runs use TRITON_ATTN). Added that baseline sentence to the Three implementations section.
- Fixed: Corpus section: "one per recent response" -> the post's word "document", plus "We infer a document is one ingested response" (the post never defines document).
- Fixed: Corpus section: "The whole structure takes 36 MB" -> "The ring and index take 36 MB". The post counts per-request token history separately (e.g. 32 MiB for 256 x 32K). Closing paragraph's "the speculator is 36 MB of GPU memory" corrected the same way.
- Fixed: Corpus section: 0.57 ms ingestion now links #architecture (it is in Architecture item 7, not Design trade-offs).
- Fixed: Acceptance table: row labels brought back to the post's ("Arctic Inference, k = 8"), and the omitted "Arctic Inference, k = 24 | 1.948" row added. Without it the table showed only the Arctic row v0.34.0 beats.
- Fixed: Acceptance arithmetic: "the hash index gives up 0.019 of them" (wrongly read as 0.019 of the 0.286) -> "By our arithmetic, the corpus adds 0.286 ... an exact search would add 0.019 more. The post puts the index's cost at about 1% of acceptance."
- Fixed: Goal two: added the post's qualifier "in any way that matters" (post: "Cost that doesn't grow with batch size or corpus size in any way that matters.").
- Fixed: Practice two: `cache_salt` defined from vLLM's Automatic Prefix Caching doc and linked; doc added to Sources.
- Fixed: Practice two: camera-frame result (1.65 / 1.64 / 1.36) now says the post calls it a tie, "plausibly because" of Arctic's in-flight index. The draft presented it as a plain demonstration.
- Fixed: Practice three: docs quote ended with a full stop inside the quotation marks; the page has a colon there. Full stop moved outside the quote.
- Fixed: Practice three: "the same request meets a different corpus each time" -> "can meet a different corpus on each run" (post: "can produce different samples on different runs").
- Fixed: What it is not: DSpark sentence relinked from our own Explainer to the first-party page (vLLM Mistral Large 4 post, #dspark-speculative-decoding: "a small non-causal transformer", own KV cache group) and reworded to "a small transformer with its own KV cache"; post added to Sources.
- Fixed: Closing: "Open-ended chat does not [repeat]" -> "repeats less" (multi-turn chat still reached 1.14x with adaptive verification).
- Fixed: Sources: PR title corrected to the real one, "[Spec Decode][MRV2] Suffix decoding speculator for Model Runner V2", with merge date 3 November 2026; release notes dated 16 November 2026 (GitHub API published_at 2026-11-16T23:22:00Z).
- Removed: "Nothing cleans the index. Entries ... stay until the backward check rejects them." The post describes no cleanup either way; now reads "The post describes no step that cleans the index. Entries that point at overwritten text drop out at the backward check."
- Removed: "It can trim too much." as the cause of 1.04x vs 1.15x on 24K-token prompts: the post gives no reason. Now "It does not always win."
- Removed: "the model accepts a token only where it would have produced that token anyway": not what any Source says and not exact for sampling. Replaced with the target model verifying every token, so the output distribution stays the model's own (post: "Drafts never change the output distribution").

</details>

### Quality of Outcome: scoring a network against an app's thresholds

`content/explainers/apis-networking/quality-of-outcome.md` · concept · 2300 words · fact-checker: 98 claims checked, 17 fixed, 1 removed

**Fills Gap Day 2026-11-29** (ADR-0012): `published` is that day; `make release` keeps it.

**Drafter asks you to check:**
- [ ] Word count is an estimate (about 2,300): shell word count was not permitted in this session.
- [ ] Every quote from RFC 10084 came via a fetch agent limited to short quotes; check each against the RFC text word for word, especially: 'a percentage on a linear scale bounded by two application-specific thresholds' (section 1), the ROP and CPUP definitions (1.2), 'how closely measured network conditions meet' (1.2), 'the midway point of the performance range' and the 'latency impact dominates' sentence (3.4), the 4.8 sampling quotes, the 5.2/5.4/5.6 quotes, and 'This network provides 94% of optimal conditions for video conferencing' (section 1).
- [ ] Formula: written in our notation as 1 - (measured - ROP) / (CPUP - ROP), clamped 0 to 1, lowest percentile times 100. RFC 3.3.2 pseudocode uses ML[i], ROP[i], CPUP[i], clamp(0, m, 1), find_min(metrics) * 100. Confirm the paraphrase matches.
- [ ] Worked example numbers (3.4): minimum 4 Mbps; ROP 99% 200 ms, 99.9% 300 ms, 1% loss; CPUP 99% 500 ms, 99.9% 600 ms, 5% loss; measured 350 ms, 375 ms, 2%, 28 Mbps; components 50 / 75 / 100; QoO 50. Do not confuse with the different Figure 1 example in 3.2 (100/200 ms, 0.1% loss).
- [ ] Our own arithmetic, not in the RFC: 'seven times' (28 / 4), and the what-if that a 99th percentile of 275 ms gives a latency component of 75. Both are marked as following from the arithmetic.
- [ ] Three 'we infer' sentences: why the rule is a minimum not an average; a passive-plus-rate-limited-active mix; the boundary between RPM and QoO. Confirm the RFC does not state these itself.
- [ ] Editor's angle said 'sample at the application's level'. The RFC does not use that wording: 4.3 says measure on the same connectivity service level the application uses, and 3.1.1 says the method 'must be able to capture characteristics of applications'. Practice one follows the RFC, not the angle's phrasing.
- [ ] Section anchors used were reported by the fetch agent, not opened one by one: #section-3.4, #section-4.8, #appendix-C, #appendix-B.1, #appendix-B.3, #appendix-B.8, #appendix-A.2, and #appendix-E for Authors' Addresses (CUJO AI affiliation). Confirm the example thresholds (under 20 ms one-way music, over 15 Mbps and 80 ms RTT cloud gaming, under 20 ms RTT VR) sit in A.2 and not another A subsection.
- [ ] RFC 9318 quote 'Measuring bandwidth is necessary but is not alone sufficient.' is cited at #section-4.1.3 (key points of the introductory talks, per the fetch agent). Confirm the wording, the section, and that RFC 9318 is October 2022 from the IAB stream with the workshop held in 2021.
- [ ] TR-452.1 PDF was not readable here. Its title, 'September 2020' date and role as the definition of Quality Attenuation are taken from RFC 10084's reference list and section 2.1. Check the PDF link resolves and the title and date match.
- [ ] Appendix B table: the draft says Quality Attenuation passes 'assess' and 'composable' and fails 'easy to articulate application requirements' (rendered in our words as 'hard to state'). Confirm against Table 1.
- [ ] RPM quote 'is calculated by dividing 60 by the round-trip time in seconds' is from draft-ietf-ippm-responsiveness-09 section 1.2 (6 July 2026, work in progress). Confirm wording and that -09 is the version to cite.
- [ ] qoosim: 'first-in, first-out queue', 'five scenarios, among them WiFi and a service outage' and the four analysis scripts are from the repository README as reported by the fetch agent. The README states no findings; the 4.8 findings are sourced to the RFC only.
- [ ] Appendix C: 25 participants, ten days, pre- and post-trial surveys, and the bias caveat are from the RFC's own summary; the underlying study paper (hosted on domos.ai) was not read and is not cited.
- [ ] Sentence 'measurements from users' devices can carry IP addresses, timestamps and usage patterns' paraphrases section 7; confirm the three items.
- [ ] Frontmatter: added related: [hdr-histograms-tail-latency] (a live, verified Explainer) and an inline link to it in practice two. The tags are mine: quality-of-outcome, latency, packet-loss, network-measurement, percentiles.
- [ ] Sources lists the Lead at its given info URL plus a 'full text' link to the .html rendering, which is where every inline anchor points.

**Fact-checker could not confirm:**
- [ ] TR-452.1 title. The PDF link resolves (HTTP 200, application/pdf) but its cover text could not be read here (no PDF renderer; embedded metadata title is a template placeholder). RFC 10084's normative reference prints 'TR-452.1: Quality Attenuation Measurement Architecture and Requirements, Revision 1, September 2020'; the Broadband Forum technical-library listing prints 'TR-452.1: Quality Attenuation Architecture and Requirements', date 2020/09. Date confirmed; the draft keeps the RFC's title. Author: open the PDF cover and settle 'Measurement'.
- [ ] Anchors were confirmed by section number against the RFC text, not clicked one by one in a browser. #appendix-E for Authors' Addresses comes from the HTML table of contents (the section is unlettered in print; Acknowledgments is #appendix-D). The new rationale link uses #section-3 (third paragraph of the Section 3 intro).
- [ ] Table 1 cell values (Quality Attenuation Yes/No/Yes; Throughput 'Yes for some applications'/Yes/No; 99th percentile No/No/No) come from a fetch agent's transcription of the RFC text. The draft's 'A lone 99th percentile fails the third' is true but the table fails it on all three.
- [ ] qoosim README refers to scenarios 'described in the Method section', which is not on the repository page; 'bufferbloat, WiFi and a service outage' is read from the five script filenames. The repository's PDF ('Evaluating QoO in Challenging Network Conditions') was not opened.
- [ ] RFC 9318: the quote is verbatim in section 4.1.3 ('Introductory Talks - Key Points'); sections after 4.2.5 were not read verbatim, so a second occurrence elsewhere is not ruled out. October 2022, IAB stream, workshop 14-16 September 2021 confirmed.
- [ ] draft-ietf-ippm-responsiveness-09 is the latest revision on the datatracker (6 July 2026, active Internet-Draft, not an RFC) and the quote is verbatim in section 1.2. The draft's own capitalisation of the metric varies ('Round-trips Per Minute' in the abstract, 'Round-Trips per Minute' in the 1.2 heading); the Piece uses the abstract's and RFC 10084 B.8's form.
- [ ] Fetched text was quoted back in fragments of at most 125 characters, so each quote in the Piece was checked as a fragment against the RFC, not by diffing whole paragraphs.
- [ ] Three 'we infer' sentences reduced to two, both confirmed as not stated by the RFC: the passive-plus-rate-limited-active mix (Section 4 and 6.3 do not recommend it) and the RPM/QoO boundary.
- [ ] Our own arithmetic, not in the RFC, rechecked: 28 / 4 = 7; a 99th percentile of 275 ms gives 1 - 75/300 = 0.75, so latency component 75; zero loss or doubled throughput leaves the minimum at 50.
- [ ] Word count not measured (no shell word count run); the size gate is the measure used: 46,061 page bytes.
- [ ] Frontmatter untouched: draft: true kept, no verified:, published/reviewed 2026-11-29 left as make daily set them. related: [hdr-histograms-tail-latency] and the inline link /distributed-systems/hdr-histograms-tail-latency/ point at a live, verified Piece under content/explainers/distributed-systems/.

**Self-edit before you verify** ([checklist](../../../docs/editorial/self-edit-checklist.md)), ticked by you while you read the draft:
- [ ] Point: I can say the point in one sentence: ______________________________
- [ ] Point: The piece covers one idea; anything else is a Related link.
- [ ] Top of the page: Title: key term in the first two words, plain words, no pun, under ~65 chars.
- [ ] Top of the page: Description: adds the "so what", has a verb, doesn't repeat the title, <=150 chars.
- [ ] Top of the page: Hook: one real, linked moment (system, number, failure), not a definition or history.
- [ ] Top of the page: Nut graf: the hook's last sentence says what this piece gives the Reader.
- [ ] Top of the page: TL;DR: the answer in plain words; a reader who stops here is not misled.
- [ ] Structure: Read only the headings: do they tell the story in order?
- [ ] Structure: No heading says "Background", "Overview", "Introduction" or "Conclusion".
- [ ] Structure: No question headings outside a Repo Profile FAQ.
- [ ] Structure: Each paragraph has one topic, stated in its first sentence.
- [ ] Structure: Each H2 is under 250 words; cut, don't pad.
- [ ] Sentences: Average about 20 words or fewer; every sentence over ~30 words is split or earns its length.
- [ ] Sentences: Active voice with a named actor ("the client retried", not "requests were retried").
- [ ] Sentences: Hardest parts use the shortest sentences.
- [ ] Words: Every technical term is defined at first use, and kept where it is the right term.
- [ ] Words: One name per thing: the Source's term every time; a synonym appears once, in brackets, only if Readers search for it.
- [ ] Words: No hype or filler word from voice rule 5's banned list (`house-byline-voice.md`), and no "there is/are" openings.
- [ ] Words: At most one analogy, and it says where it stops being true.
- [ ] Words: No idioms or pop-culture references a non-native reader would miss.
- [ ] Teaching: A concrete example comes before the abstract statement.
- [ ] Teaching: At least one worked example with real numbers (Concept, Case Study, Comparison).
- [ ] Teaching: Every "what" has a "why" or a cost.
- [ ] Teaching: The common confusion is named and corrected ("what it is not").
- [ ] Teaching: The text walks the diagram box by box; the diagram is never left to speak alone.
- [ ] Teaching: Code: introduced by a sentence, realistic, under its licence; README commands verbatim.
- [ ] Evidence: Every claim has its link where the claim is made.
- [ ] Evidence: Every number has a unit, a date or version, what it is compared with, and its caveat.
- [ ] Evidence: Quotes are exact, short, credited, and followed by our own analysis.
- [ ] Evidence: Each inference says "we infer" in its own sentence.
- [ ] Our contribution: Name what this Piece adds that no Source says: ____________________
- [ ] Our contribution: Delete every paragraph that only restates a Source.
- [ ] Ending: The last section tells the Reader what they can now do, measure or decide.
- [ ] Ending: No new idea in the last paragraph; no recap of what they just read.
- [ ] Last pass: Read it aloud once. Fix every place you stumbled or got bored.
- [ ] Last pass: Cut big (sections, paragraphs), then small (words). Then cut 10% more.

Minutes spent: __

<details><summary>What the fact-checker changed</summary>

- Fixed: Section 3.4 quote was not a verbatim sentence: the RFC sentence runs on ('...throughput impacts and that the network overall provides conditions at the midway point of the performance range.'). Rewrote as two fragments of that one sentence, with no period inside the quotes, and dropped 'It adds'.
- Fixed: Five quotes ended with a period inside the quotation marks where the RFC sentence continues. Moved the period outside: 'Participants used specially equipped routers in their homes for ten days' (App. C), 'It is not possible to compose 99th-percentile values' (B.3), 'switching between Quality Attenuation and QoO requires no additional measurements' (4.1, RFC has a comma), 'Operators should therefore repeat measurements periodically' (4.4), 'Direct use of the approach described below in production scenarios is discouraged' (4.9).
- Fixed: 'We infer why the rule is a minimum' was wrong as an inference: the Section 3 intro states the rationale ('the most degraded performance dimension is likely to determine the application's perceived quality'). Now attributed to the RFC and linked to #section-3; the averaging point kept as 'In our words'.
- Fixed: 'Throughput fails the first' contradicted Table 1 (Throughput: 'Yes for some applications' / Yes / No). Now 'Throughput passes the first for some applications only'.
- Fixed: qoosim: 'The authors' repository simulates ... under five scenarios' changed to what the README and RFC say: the RFC cites it as its simulation study (linked 4.8); simulator models a FIFO queue; five scenario scripts cover bufferbloat, WiFi and a service outage (two bufferbloat, two WiFi, one outage).
- Fixed: qoosim scripts in the closing section: 'thresholds' changed to 'requirements' (README: 'Tests different application requirements').
- Fixed: Sources: qoosim credited to 'CUJO AI', which the repository page never says. Now 'getCUJO' with the About line's capitalisation, plus 'cited by RFC 10084 as its simulation study'.
- Fixed: Section 4.3: 'pass through the same prioritisation and Quality of Service mechanisms' changed to 'account for any prioritisation and Quality of Service mechanisms that affect the application'; 'corporate tiers or network slices' changed to 'corporate customer tiers or network slicing'.
- Fixed: Section 3.1.1 examples reworded to the RFC: downloads tolerate latency better than real-time applications; video conferences often sensitive to a high 90th percentile; online gaming has a low tolerance for a high 99th. 'equal to the application's load' changed to 'equivalent to'.
- Fixed: Section 3.1.2: invented purpose 'So that a reader can judge a score' replaced with the RFC's ('to support reproducibility and enable confidence analysis'); 'each result reported with its conditions' changed to 'each measurement reported with its metadata'.
- Fixed: Section 4.4: added 'Congestion varies and' so the 'therefore' matches the RFC's two causes (congestion-driven variation and path diversity).
- Fixed: Section 4.8 threshold sensitivity: 'when the measured distribution sits near a threshold' changed to 'most of all when' (RFC: 'especially when').
- Fixed: Section 3.1: 'Throughput tests usually need active testing' changed to 'usually involve' (RFC wording).
- Fixed: Section 2.1: 'latency distribution and packet loss probability' made plural as in the RFC.
- Fixed: Section 3.2.2: 'not define a standard way to derive the thresholds' changed to 'to create a requirement specification' (what the RFC says it does not standardise).
- Fixed: Section 5.5: 'is the authors' choice, made to reduce complexity' changed to 'was chosen to reduce complexity' (RFC does not say 'authors').
- Fixed: Section 4.6: 'one ROP and CPUP pair per quality level' changed to 'ROP and CPUP thresholds for each quality level' (RFC: 'multiple ROP and CPUP thresholds corresponding to different quality levels').
- Removed: 'Scored per segment, the same arithmetic shows which one lowers a path's score.' Section 4.2 does not say this; replaced with what it does say (QoO stays valuable for troubleshooting individual segments).

</details>

### Not drafted

- none

<details><summary>Leads the editor rejected</summary>

- `n4hbgcgq`: OpenFGA timeout advisory: gives trigger conditions but no root cause, and no live Explainer squarely teaches failing closed on a timed-out or cancelled check; the rest of its value is the upgrade to v1.23.0 (a Bulletin, none allowed today).
- `ip6zbfzj`: http4s Ember duplicate Content-Length: real mechanism, but the advisory dates from July 2026 and the same Explainer (http-connection-reuse) is better served by the Traefik Lead; remaining value is the upgrade (a Bulletin, none allowed today).
- `ltw7aqsi`: Pion DTLS signature scheme confusion: detailed mechanism, but no live Explainer teaches the lesson (binding a signature scheme to the key type); otherwise a Bulletin, none allowed today.
- `4q6wfivi`: GitHub Actions incident status page: 26 minutes, no cause stated, root cause analysis only promised.
- `l4r4vj5u`: Node.js 26.14.0: a release list of semver-minor backports, no design change and no security fix.
- `dt5xhpop`: Node.js 24.23.0: LTS release list, same as 26.14.0; no design change.
- `dcyoqxyh`: Cloudflare on post-quantum safety: commentary on new lattice cryptanalysis papers with no system or mechanism described, no Reader action, and no live Explainer teaches the lesson.
- `ygg444bk`: Cloudflare Search for Agents: product announcement; only the client-facing flow is described, the backend (crawl, chunking, ranking) is deferred to docs.
- `34fjikb2`: Netflix GlowNet: Source returned HTTP 403 to the fetch, so its mechanism could not be confirmed; reconsider if the Author can read it.
- `yrdrkl5j`: APNIC guest post on DetNet as a Service: summary of a research prototype (zkVM proof of network-calculus admission on Ethereum), no deployed system, and thin on time-sensitive networking itself.
- `lregvcvd`: DuckDB Star Trek post: an essay testing text-to-SQL against an invented schema, not an architectural idea.
- `2uz33vjs`: DuckDB SproutMe story: vendor-published customer story, thin on mechanism (no data volume, version or failure modes).
- `ntmpi62r`: Inside Java JVM memory troubleshooting: the page is only a talk abstract, no readable mechanism.
- `qthpdedh`: JDK 28 jlink strip-debug heads-up: a short notice whose only value is the action (a Bulletin, none allowed today).
- `pqdchiqi`: Distributed E-Maj 0.9.1: release announcement, test-only version, coordination protocol not described.
- `vqnwvl2k`: GitHub deprecating redirect URI fragments: only value is the migration action (a Bulletin, none allowed today).
- `vaptdgpl`: Claude Opus 4.8 (fast) deprecation in Copilot: only value is the action (a Bulletin, none allowed today).
- `dsnup4gl`: Commission accepts Meta's DSA commitments: a regulator's decision with no architecture lesson (a Bulletin, none allowed today).
- `2qedcqm7`: Tinyauth X-Original-URL bypass: only value is the patch (a Bulletin, none allowed today); no live Explainer teaches trusting proxy-set headers.
- `2ygddbtx`: cross-spawn command injection on Windows: only value is the patch (a Bulletin, none allowed today).
- `7zzk5x47`: React Router prototype pollution: only value is the patch (a Bulletin, none allowed today).
- `fdefuopn`: React Router SSR denial of service: only value is the patch (a Bulletin, none allowed today).
- `ie6q7vpf`: PyTables unpickling RCE: only value is the patch (a Bulletin, none allowed today).
- `mpxurm3f`: Socket.IO Engine.IO DoS: only value is the patch (a Bulletin, none allowed today).
- `4r6jhbdh`: CISA KEV entry for Rejetto HFS: a CVE record with only an action (a Bulletin, none allowed today).
- `5o7jp5bb`: CISA KEV entry for TYPO3: a CVE record with only an action (a Bulletin, none allowed today).
- `elxk52ui`: RFC 10068 PCEP circuit-style policies: carrier traffic-engineering extension, outside what the Reader runs.
- `n6eqmgis`: RFC 10086 adaptive YANG notification subscription: narrow network-management extension; weaker than the three RFCs picked.
- `b6eqqt3g`: RFC 10064 YANG model for network slices: a data model, no architectural idea to teach.
- `yil5rwpr`: RFC 10083 YANG model for AMT: a data model, no architectural idea to teach.
- `3w7m2u5t`: pgDay Paris 2027: event announcement.
- `xvhhe7uc`: arcodash 0.2: third-party product release announcement, no mechanism.
- `bbbpx3z3`: Google GenFocal: climate-modelling research, outside the six Verticals.
- `ii6ycyvy`: Copilot for JetBrains changelog: feature announcement, no action and no lesson.
- `gdntv466`: npm batch approval for staged packages: feature announcement, no required action and no live Explainer to teach it.
- `vtkcrm6t`: HashiCorp Terraform feature roundup: a release list.
- `lpqgp6mf`: HashiCorp Nomad year in review: retrospective marketing, a release list.
- `kbpfenij`: HashiCorp Vault for AI on Kubernetes: vendor solution post, not a genuine choice between alternatives.
- `5puitaee`: Rust 1.100.1: point release with fixes only.
- `ybd66hrc`: APNIC DNS topics at IETF 127: a roundup of several drafts, not one named idea.

</details>

