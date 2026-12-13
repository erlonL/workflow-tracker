# Workflow Tracker Changelog

- **Author:** erlonL
- **Status:** Draft
- **Date:** 2026-12-13
- **Input:** Author's four observations on the Stripe API changelog, from conversation (2026-12-13): (1) entry titles are short, comprehensive and still engaging to click, and opening one shows a Markdown-flavoured page with more detail on that single change; (2) page sizing, where text is never oversized; (3) search, and filtering by category or product and by breaking changes, where in our adaptation "product" means a specific repo; (4) typography and colour hierarchy, with primary, secondary and tertiary text placed thoughtfully and restrained colours. Sources and their limits are listed under What Stripe Does.

## Overview

The project site gets a changelog: a dated list of notable changes to Workflow Tracker, with one Markdown file per change and one page per entry. Readers can search the list and filter it by repo, category and breaking change.

The model is Stripe's API changelog, with one substitution: a repo takes the place of Stripe's product. The visual treatment follows the marble identity already in `site/src/styles.css` (ink, blue, hairlines, 12px radius), not Stripe's.

`site/` is published, so entries are drafted and approved before they are committed, as decisions are.

## What Stripe Does

Sources read:

- Index: https://docs.stripe.com/changelog (first 60 rows read as text, plus raw markup)
- Entry: https://docs.stripe.com/changelog/endive/2026-11-18/payment-links-update-capture-method (the example)
- Entry: https://docs.stripe.com/changelog/endive/2026-09-30/removes-the-payment-method-types-parameter-from-payment-intents-and-setup-intents (breaking, `api`)
- Entry: https://docs.stripe.com/changelog/endive/2026-09-30/deprecate-payment-request-button (breaking, `stripejs`)
- Stylesheets: `b.stripecdn.com/docs-statics-srv/assets/` `sail.205757ec34a2cc4626b9.css`, `docs.133e5cc6445c3c9e8459.css`, `frontend.3211cb7d03488d7385c2.css`

Stripe's pages were not seen visually. Layout claims come from the Markdown copy and the page markup. Anything not confirmed is marked **[unverified]**. Measured values come from Stripe's CSS; estimates are labelled.

### Index page

- **Frame.** The changelog sits inside the docs site shell. The markup has a sidebar with release-line selectors (Endive, Dahlia, Clover, Basil, Acacia, "Previous versions"). Its position and width are **[unverified]**.
- **Sections.** H1 "Changelog", then a banner about the Stripe CLI and agent skills, then one H1 per release line, an H2 per version (`2026-11-18.endive`, `2026-10-28.preview`), an H3 per topic group ("Payments", "Billing and invoicing", "Treasury", "Connect and Accounts v2", "Additional updates"), and one table per group.
- **Row anatomy.** Four columns: Title, Affected Products, Breaking change?, Category. The title links to the entry. **There is no per-row date.** The date lives in the version heading and the URL. Breaking is the text "Breaking" or "Non-breaking" in the Markdown copy. Whether the live page draws a coloured badge is **[unverified]**.
- **Category and products.** Category is `api` or `stripejs`; the topic comes from the H3 group. Products are comma-separated ("Connect, Payments"), with "All products" and "23 products, Atlas through Treasury" for cross-cutting entries.
- **Search and filters.** The markup has one search input (`placeholder="Search..."`) and a sticky filter bar (`docs-changelog-sticky-filter-bar`) with exactly three chips: **Category** (radio-style), **Product** (checkbox-style) and **Breaking changes** (checkbox-style). There is no date filter. Whether chips combine with AND or OR, whether they update the URL, and whether a result count shows are **[unverified]**.
- **URLs.** `/changelog/{release-line}/{YYYY-MM-DD}/{slug}`. Slugs are kebab-case and often shortened from the title. Each page also has a `.md` variant. Preview and GA entries for the same date share a folder.
- **Sample of 60 rows.** Eight are breaking, all in preview sections (`2026-10-28.preview`, `2026-11-18.preview`). Titles run 40 to 89 characters, median 62.5. 47 of 60 begin with "Adds". The total entry count was not taken; the index text is about 244,000 characters.

### Entry page

- **Title.** H1 stating the change in one sentence.
- **Metadata.** None appears above the body in the Markdown copy. The date is in the URL. Category and products are not repeated on the page **[unverified for the live page]**.
- **Body, in order.**
  1. "What's new": one paragraph.
  2. "Why is this a breaking change?": present on both breaking entries opened and absent from the non-breaking example.
  3. "Impact": who is affected and what to do before upgrading.
  4. "Changes": a table per field change, one per SDK language. The markup has one tablist with eight tabs.
  5. "Upgrade": numbered steps per SDK.
  6. "Related changes": bulleted links to other entries from the same version. Four on the example, 24 on the 2026-09-30 breaking entry.
- **Links back.** No back link appears in the Markdown copy. Navigation is by the sidebar **[unverified]**.
- **Source inconsistency.** The 2026-09-30 breaking entry tells developers to remove the parameter "before upgrading to API version `2026-08-26.preview`", while the entry itself is `2026-09-30.endive`. Body text can drift from the metadata.
- **Fetch artefact.** The fetched copies open with a Portuguese banner ("Comece aqui"). That is page chrome, not entry content.

## Design Analysis

### 1. Titles: short, specific, and worth clicking

What works:

- **The title is the change.** "Removes the payment method types parameter from Payment Intents and Setup Intents" tells the reader whether it matters without a click. Object and parameter names make the title searchable and recognisable.
- **Verb first.** 47 of 60 begin with "Adds". The rest use Updates, Removes, Renames, Makes, Allows, Expands, Documents, "Create" and one plain statement. The first word says whether something is new or something existing changed.
- **Breaking is not in the title.** It sits in its own column, so titles stay clean and the flag can be filtered on.
- **Length follows specificity.** The median is 62.5 characters. The longest titles name several things at once rather than padding.
- **One change per page.** The title promises one change, and the page covers only that change in fixed sections. The title can stay short because the detail is one click away. Each change gets its own URL, so it can be linked.

The click works because the title makes a concrete claim and the page pays it off.

To avoid: 7 of 60 titles exceed 80 characters and will wrap on narrow screens. Stripe's visible title limit, if any, is **[unverified]**.

### 2. Page sizing

Measured from Stripe's CSS:

| Role | Size / line height | Weight | Source |
| --- | --- | --- | --- |
| Type scale | 11, 12, 13, 14, 15, 16, 20, 24, 28, 32, 48, 56 px | 400, 500, 700 | `--sail-font-size-*`, `--sail-font-weight-*` |
| Font | System stack | | `--sail-font-system` |
| Docs heading | 32px | 700 | `.Heading` |
| Changelog heading | 20px | | `.Heading--isChangelog` |
| Entry title | 40px line height; size estimated at 32px | 700 | Atomic class rules (size not resolved) |
| Table body | 14px / 20px | | `.Table tbody td` |
| Table header | 13px, uppercase | | `.Table thead p` |
| Vertical spacing unit | 12px | | `--default-vertical-spacing` |

Not measured: prose size, prose line length, and content column width.

Why it works: list rows are 14px, so many rows fit on one screen. The largest text on the index is the page H1. Nothing in the list competes with the title.

Our site, from `styles.css`:

- List rows: 15px, matching the `html` base size.
- Page H1: 40px, matching `.register h1`.
- Date headings: 20px, matching `.card h2`.
- Entry title: 28px, matching `.cap h2`.
- Entry prose (estimate): 15px with 1.6 line height, in a column about 66 characters wide (roughly 540px in Satoshi).

### 3. Search and filters, with product mapped to repo

What works:

- The filters answer the questions a reader asks when planning an upgrade: "Is it breaking?", "Which surface?", "Which product?". Breaking is the most important.
- Product is multi-select because one row can list several products. Our entries have one repo each, so the repo filter is simpler, but it stays multi-select so readers can compare two repos.
- One search field and no other controls.
- No date filter. The date headings do that job.

Gaps: result counts, empty states and the combination logic are **[unverified]**.

Adaptation. "Product" becomes "repo": a slug from a fixed list in the site config. Each entry has exactly one repo.

| Control | Input | Stripe analogue | Behaviour (proposed) |
| --- | --- | --- | --- |
| Search | Text field, placeholder "Search..." | Search | Case-insensitive match over title and body. Stored as `q`. |
| Repo | Checkbox chips | Product | Multi-select. OR within the group. |
| Category | Radio chips with "All" | Category | Single select. |
| Breaking only | Toggle chip | Breaking changes | On shows only `breaking: true`. |

Combination: AND across groups, OR within repo. Filter state lives in the query string (for example `?repo=workflow-tracker&category=analysis&breaking=1&q=retro`) so a filtered view can be shared. Date groups with no matches are hidden. A count ("3 changes") sits beside the search field. An empty state reads "No changes match these filters" with a reset link. The filter bar is sticky below the 68px nav on desktop, as Stripe's markup suggests (`docs-changelog-sticky-filter-bar`).

### 4. Typography and colour hierarchy

Stripe's palette, from Sail tokens:

| Role | Stripe token | Value | Contrast on white (computed) |
| --- | --- | --- | --- |
| Primary (headings) | `--sail-color-text-black` | #000000 | 21:1 |
| Body and table headers | `--sail-color-text` (gray-700) | #3C4257 | 10.0:1 |
| Secondary | `--sail-color-text-gray` (gray-500) | #697386 | 4.8:1 |
| Link | `--sail-color-text-blue` (blue-500) | #5469D4 | 4.8:1 |
| Borders and surfaces | gray-100, gray-50 | #E3E8EE, #F7FAFC | decorative |

How the hierarchy works: Stripe builds it from size, weight and grey steps, not colour. Headings are near-black, body is dark slate, secondary text is mid slate, and blue appears only on links. In the table, the title is the first column and metadata follows it. The date is a heading above the group. The column order is from the Markdown copy; the visual weight of each column is **[unverified]**.

What the marble site does today:

- `--ink` (#0B0B0C) for primary text: 19.7:1.
- `#4a4a4d` and `#6b6b6d` for body and muted text. These are literals in `styles.css`, not variables.
- `--gray` (#858586) is 3.7:1 on white. It is used for `.foot` at 13px, which is below AA for text that small.
- `--blue` (#01A1E1) is 2.9:1 on white. It is used for `.link`, so link text fails AA. It also fails the 3:1 needed for focus indicators.
- `#036a96`, already used for an icon in `.card header .icon`, is 6.0:1 on white. It can carry text.
- The decisions page pill `.pill.bad` (#96482c on #FBE9E2) is 5.5:1.

Recommendation:

- Titles in `--ink`. The row hover adds an underline rather than blue, so the list has no blue text.
- Metadata in a new `--text-muted`, not `--gray`.
- Focus rings and link text in a new `--blue-ink`. `--blue` stays for the marble, the progress bar and decorative accents.
- One accent family plus neutrals. The breaking flag reuses the existing pill colours. Do not use `--claude` (coral): it is the Claude mark's colour in the sprite and would read as Claude branding.

## Adaptation for workflow-tracker

### Entry data model

| Field | Type | Rule |
| --- | --- | --- |
| `title` | string | Required. 80 characters at most; the build fails above that. Target 60. |
| `date` | `YYYY-MM-DD` | Required. The date the change landed on `main`. |
| `repo` | slug | Required. One value from the repo list in site config. |
| `category` | enum | Required. One of `capture`, `analysis`, `install`, `desktop`, `site`. |
| `breaking` | boolean | Required. True when the author must change a command, config file, or stored data to keep working. |
| Body | Markdown | Required section "What changed". Breaking entries add "Why it is breaking" and "What to do". |

Storage: one file per entry in `site/changelog/entries/`, named `YYYY-MM-DD-slug.md`. The front matter holds the fields above and the body holds the prose. Illustrative example (no such change exists):

```markdown
---
title: Adds a dry-run option to the analyze command
date: 2026-12-13
repo: workflow-tracker
category: analysis
breaking: false
---

The `analyze` command accepts `--dry-run`. It prints the bundle it would write and starts no CLI runs.
```

Build: a step reads the files, checks the front matter (a missing field, an unknown repo or category, or a title over 80 characters fails the build), renders each body to HTML, and writes a JSON list of metadata for the index filters. `site/package.json` has no Markdown dependency today (it lists `gsap`, `lenis`, `playwright`, `vite`), so a parser is an open question.

### Index layout

- Header: H1 "Changelog" (40px, 700), then a 17px lead in `--text-body`: "Notable changes to Workflow Tracker, one entry per change."
- Filter bar: full-width search, then the chips. Sticky below the nav on desktop; static on narrow screens.
- Groups: a date heading (20px, 700), then rows separated by `--line` hairlines.
- Row: title on the left (15px, weight 500, `--ink`). On the right, the repo slug in mono 13px on a `--soft` tag, the category in `--text-muted`, and a breaking pill only when `breaking: true`. The whole row is the link. Hover adds `--soft` background and an underline.
- At 560px and below, the metadata wraps under the title, as `.card header` already does.
- Maximum width 800px, matching `.register`.

### Entry page

- Breadcrumb: "Changelog / 2026-12-13".
- H1 title (28px, 700).
- Meta line: date, repo slug, category, and the breaking pill when set.
- Body.
- "Related": up to five entries with the same date or repo, generated at build time.
- "Back to changelog" returns to the list with the query string the reader came from.

URLs: `/changelog/` for the index and `/changelog/2026-12-13/adds-a-dry-run-option-to-the-analyze-command/` for an entry. The date-then-slug order mirrors Stripe's. If two entries share a date and a slug, the second gets `-2`.

### Tokens

Type:

| Token | Value | Matches existing |
| --- | --- | --- |
| `--changelog-h1` | 40px / 1.1, 700, letter-spacing -0.03em | `.register h1` |
| `--entry-h1` | 28px / 1.1, 700, letter-spacing -0.025em | `.cap h2` |
| `--date-h2` | 20px / 1.25, 700, letter-spacing -0.015em | `.card h2` |
| `--row-title` | 15px / 22px, 500 | new |
| `--meta` | 13px, 400 | size from `.card .days span` |
| `--body` | 15px / 1.6, 400 | size from `html`; `.cap p` uses 1.5 |
| `--code` | 13px, `--mono` | new |

Colour (names from `styles.css` where they exist; new names are marked):

| Role | Token | Value | Contrast on white |
| --- | --- | --- | --- |
| Primary text | `--ink` | #0B0B0C | 19.7:1 |
| Secondary text | `--text-body` (new) | #4a4a4d | 8.8:1 |
| Tertiary text | `--text-muted` (new) | #6b6b6d | 5.3:1 |
| Link text, focus ring | `--blue-ink` (new) | #036a96 | 6.0:1 |
| Accent, marble, progress | `--blue` | #01A1E1 | 2.9:1 (non-text only) |
| Hairlines | `--line` | rgba(133,133,134,.28) | decorative |
| Hover, repo tag | `--soft` | rgba(133,133,134,.08) | decorative |
| Surface band | `--surface` (new) | #F6F8F9 | decorative |
| Breaking pill background | `--warn-bg` (new) | #FBE9E2 | with `--warn-ink`: 5.5:1 |
| Breaking pill text | `--warn-ink` (new) | #96482c | |

Proposed additions to `:root`. The values are the literals already in `styles.css`. Not added; this document only proposes them:

```css
--text-body: #4a4a4d;
--text-muted: #6b6b6d;
--blue-ink: #036a96;
--surface: #F6F8F9;
--warn-bg: #FBE9E2;
--warn-ink: #96482c;
```

The marble orb stays in the nav brand only, as now. The changelog adds no hues.

### Title rules

1. 80 characters at most (the build fails above that). Target 60. Stripe's median is 62.
2. Lead with a present-tense verb: Adds, Removes, Changes, Fixes, Renames, Stops, Speeds up, Documents.
3. Name the thing that changed, using the word a user would search for: a command, flag, file, or stage.
4. Say what the user sees, not how it was built. "Stops analyze reading transcripts outside the period" beats "Refactors transcript index".
5. Never write "breaking" in the title. The flag shows it.
6. Sentence case, no final period, no emoji, no commit prefix such as "feat:", no issue numbers.
7. One change per entry. If the title needs "and", write two entries.

### Non-goals

- RSS or Atom feeds and email in v1 (see open questions).
- Comments, reactions, or view counts.
- Release lines, version pinning, or per-SDK upgrade tabs. The tracker has no SDKs.
- Generating entries from git history in v1.
- Server-side search or a search library. A short list filters in memory.
- Translations.
- Changing `styles.css`, the decisions page, or any other file. The tokens above are proposals only.

### Open questions

1. Repo list: fixed in site config, or read from the tracker's project list? Only repos the author approves should appear, because `site/` is public.
2. Category values: surface-based (proposed) or commit types (`feat`, `fix`, `chore`)? Commit types are familiar but repeat git history.
3. Date: merge date or release date?
4. Markdown: add a parser (the first content dependency in `site/`) or write a small build script?
5. Approval: should drafts go through the same accept-and-approve step as decisions before commit? Proposed: yes.
6. Show "Non-breaking" explicitly, as Stripe does? Proposed: no; silence is clearer.
7. Feed in v1? Undecided.
8. Pin breaking entries to the top of their date group? Proposed: no.

## Alternatives Considered

- **One long feed with no entry pages.** Not selected: titles cannot be linked and the detail has nowhere to go. Trade-off: a simpler build with no per-entry layout.
- **Entries as JSON, like `site/decisions/decisions.json`.** Not selected: Markdown reads and reviews better in a diff and suits prose. Trade-off: needs a parser at build time.
- **Generating entries from commits.** Not selected for v1: commit subjects are terse (for example "chore: updated .gitignore and README.md") and would publish noise. Trade-off: writing effort for each change.
- **Stripe-style release lines.** Not selected: the tracker has one line, so date groups carry the same information.
- **A search library.** Not selected for v1: a short list filters in memory. Revisit when the list reaches the hundreds (estimate).
- **Site blue for link text.** Not selected: `--blue` is 2.9:1 on white. `--blue-ink` is used instead.
- **Coral `--claude` for the breaking flag.** Not selected: it is the Claude mark's colour. The existing pill colours are reused.
