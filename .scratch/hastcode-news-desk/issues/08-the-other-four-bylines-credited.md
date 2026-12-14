# 08: The other four bylines are credited on their beats

**What to build:** Tomas Eklund (cloud and developer tools), Kenji Hallberg (OS, browsers and runtimes), Anjali Subramanian (AI platforms) and Devon Gallagher (standards and protocols) work exactly as Nadia Okafor does after ticket 06: mapped to their beat, written into skeletons, enforced by the build, shown with "(house byline)", each with a disclosed profile. After this, no new Bulletin is credited to the Publisher.

**Blocked by:** 01 (the fifth beat), 06 (the security tracer), 07 (the four style guides)

**Status:** resolved

- [x] Four Author files, organization kind, each with the standard disclosure and a description of how the byline covers its beat, drawn from its style guide
- [x] All five beats are mapped; the build fails a Bulletin on any beat without its byline
- [x] Skeleton seam: a skeleton on each of the four beats carries its byline
- [x] The About page's list of house bylines includes the five, with the same one sentence saying they are house names
- [x] The editorial skill's roster and artifact table include the five and no longer say Bulletins are credited to the Publisher
- [x] The Bulletin writing guide and template no longer mention the Publisher credit; GLOSSARY "Publisher" and "Bulletin" say a Bulletin takes its beat's House Byline
- [x] The runbook and README describe five bylines on Bulletins; the runbook test passes
- [x] `make test` passes

## Comments

**2026-12-15, resolved.** Branch `feat/news-desk-08-four-bylines`, from `feat/news-desk` at `5247243` (still the tip at merge time, so no merge commit). Commits: `9bc7535` ("Credit the other four Bulletin beats to their house bylines"), `a5e799a` ("Say on About and the Editorial Policy that every Bulletin has a house byline"), `d7b3ca3` ("Describe five house bylines on Bulletins in the docs and drop the Publisher credit"), `e9b1721` ("Build the filled kind templates with every beat's byline").

How it works: `site.yaml` `bylines.bulletins` maps all five beats. Rule `byline-area` (`builder/step_validate_bulletin_byline.go`) now fails, once any beat is mapped, each beat with no entry (config error) and each Bulletin on such a beat. So a real site cannot fall back to the Publisher. Only a site that maps no beat at all still credits its Bulletins to HastCode, with no author. That is `buildtest.Config()`, which the older Bulletin tests use. `make lead` refuses a beat with no byline, as it refuses such a Vertical, and the skeleton's "drop the author line" branch is gone.

Tests that prove each criterion:

- Author files `content/authors/{tomas-eklund,kenji-hallberg,anjali-subramanian,devon-gallagher}.md`, each with Nadia Okafor's exact Reviewer sentence: `builder/house_bylines_test.go` (all four added to `areaBylines`), `builder/bulletin_byline_test.go` `TestBulletinByline_EachBylinesPageListsItsBulletinsAndSaysItIsAHouseName` (five beats × draft in a Preview / draft in Production / live × no Reviewer / Reviewers; `house-byline` and `ai-note` clean), and `builder/reviewers_on_pages_test.go` (the swap finds all five sentences).
- Mapping and build rule: `builder/bylines_test.go` `TestBylines_SiteYAMLCreditsEveryBulletinBeatItsByline` (the repo's `site.yaml`); `bulletin_byline_test.go` `…AWrongOrMissingBylineOnAnyBeatIsABuildError`, `…ABeatSiteYAMLLeavesWithoutABylineIsABuildError`, `…AnAuthorWhereSiteYAMLMapsNoBeatIsABuildError`, `…EachBeatsBulletinShowsItsLinkedNameWithHouseByline` (and the Markdown twin), `…TheNewsArticleNamesTheBylineAsAnOrganizationAndHastCodeAsPublisher` (all five beats).
- Skeleton seam: `internal/intake/pick_byline_test.go` `TestPick_ABulletinSkeletonCarriesItsBeatsByline` (five beats) and `TestPick_RefusesABeatSiteYAMLGivesNoByline`; `pick_build_test.go` builds the skeletons with all five profiles.
- About: the sentence above the list now reads "Every Explainer, Brief and Bulletin is credited to one of HastCode's house bylines:" (`internal/views/partial_owner.templ`). The list is built from the organization-kind Author files, so it includes the five, and the "house names" sentence is unchanged. `builder/owner_test.go` `requireEveryHouseBylineDisclosed` checks both sentences.
- Editorial Policy: Bulletins are no longer "credited to HastCode itself". Each one is credited to the house byline for its beat, with "(house byline)" beside the name (`TestOwner_TheSitesOwnPagesLinkTheSectionAndDescribeBulletins`). None of the passages that `step_transform_reviewer_wording.go` swaps were touched.
- Docs: GLOSSARY "Bulletin" and "Publisher", the Bulletin writing guide, template and house voice guide, the four style guides' "Area" (the "until then … HastCode" sentence is gone), `docs/editorial/query-first-guide.md` (the beat artifact table names each byline), the hastcode-editorial skill (the roster of fourteen, with the five by beat), README and runbook section 7 and its glossary. `scripts/daily` tests (runbook and docs) pass.
- `make test`: passed in full (exit 0). `make lint`: 0 issues.

**For the Author.**

- I also changed the document list in the Editorial Policy's "Bulletins" paragraph. It said "a filing or a regulator's decision", which ADR-0020 rules out and which ticket 02 missed. It now reads "a deprecation notice, a root-cause report or a specification" and "when there is anything to do, what to do", matching GLOSSARY. This is a live page. Say here if you want that change reverted.
- The four new profiles are built in Production now, as every Author file is. While no Reviewer is listed, each one says what the nine older profiles say, as Nadia Okafor's does.
