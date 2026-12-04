# Delivery gate

Scope: the static site in `site/` and the documentation it carries. Antislop
mode: during. Date: 2026-12-04.

Direction: field manual / editorial site for a private terminal client.
Dials: ENERGY 2 / RHYTHM 2 / MOTION 1.

## Block 1: Hard Gate

- R-02 PASS: no em dash character in any HTML, CSS or Markdown file under `site/`.
- R-03 PASS: no page horizontal overflow at 390, 768, 1024 or 1440 CSS px. Code blocks scroll inside their own frame. Primary nav, footer, TOC and the secondary text link have at least a 44 px mobile target.
- R-17 PASS: only real values are shown: server addresses, the client version, key names and gift facts visible in the screenshots. No invented statistics.
- R-18 PASS: no testimonials or invented people. The support profile is a public account captured from the running client.
- R-23 PASS: no logo, avatar or statistics asset was invented. The wordmark is text, the images are product screenshots, and the navigation is derived from pages that exist.
- R-24 PASS: every navigation item resolves to an existing page or anchor. The audit checks all local `href` targets and anchors.
- R-25 PASS: body, muted, accent, footer and code pairings were run through the contrast checker; all pass AA. The page also has a Lighthouse accessibility score of 1.
- R-26 PASS: the site has no buttons or forms. Every link has a real file, anchor or external destination. No dead controls.
- R-27 PASS: not applicable to a static document site with no data view. The product's own loading, empty and error states are described in the client guide.
- R-28 PASS: no FAQ section.
- R-32 PASS: native links, logical source order, visible `:focus-visible` outline, no `outline: none`, no focus traps.
- R-33 PASS: no feature was patched by a script. The screenshot cropping and content edits were one-time authoring steps; the delivered source is the HTML and CSS in this folder.
- R-34 PASS: no theme toggle is shipped. The field-manual light theme is the deliberate fixed theme; the terminal product is shown in its own dark screenshots.
- R-35 PASS: the site was served over HTTP and opened in Chromium on localhost and at `http://26.40.159.83:8124/` over Radmin VPN. The overview loaded, and the primary nav was clicked through: Client guide, Plugin guide and Install. Console errors were empty on all three pages, network failures were empty, and Lighthouse returned 1.0 for accessibility, best practices and SEO on each page. The full link and anchor audit passes. The principal local links were also fetched with HTTP 200.
- R-36 PASS: no security, compliance, performance or customer claims. The GPL-3.0 license and the MTProto base are documented facts of the project.
- R-37 PASS: direction is written in `site/README.md` and at the top of `site/assets/site.css`; the page is not an undirected draft.
- R-38 PASS: commands, paths, permissions, protocol messages and screenshots come from the implementation. Nothing is a fabricated feature.
- R-39 PASS: `html lang`, a unique title per page, header/nav/main/footer landmarks, one h1, ordered headings, alt text on every image, dimensions on every image, cursor pointer on links, visible focus, hover and active states, and no motion that ignores reduced-motion.
- R-40 PASS: every image has width and height; the hero is an eager `<img>` with `fetchpriority="high"`; there is no JavaScript, no third-party script and no reported performance number.

## Block 2: Purpose-Gate

- R-01 PASS: paper, ink and one oxide accent. No gradient, glow, radial orb or neon palette. The accent marks navigation and the one primary action.
- R-04 PASS: no icon set and no decorative icons. The product screenshots carry the visual evidence.
- R-06 PASS: serif headings carry the field-manual voice, sans carries reading, monospace is limited to commands, keys and paths. The reason is in the CSS header.
- R-07 PASS: no grid, blueprint or dot texture. The paper is solid; the screenshot's offset shadow is a print register mark, not a pattern.
- R-08 PASS: no decorative arrows on buttons or links.
- R-09 PASS: no capsule badges, status dots or eyebrow pills. The version label is plain text with a real value.
- R-10 PASS: no glassmorphism or backdrop blur.
- R-12 PASS: one selective shadow, under the hero screenshot, to lift the dark product plate off the paper. The rest of the page is flat.
- R-13 PASS: no glow.
- R-14 PASS: the feature ledger is not a card grid. Its rows carry different lengths of content and the hierarchy is the reading order.
- R-19 PASS: only hover and active color changes and optional smooth scrolling under `prefers-reduced-motion: no-preference`. No loop, no reveal, no floating.
- R-22 PASS: no illustrations. The images are real screenshots and one crop of the login screen.

## Block 3: Quality Locks and Liveliness

- R-05 PASS: the page uses a hero, a ledger, full-width plates, a two-column key table, a code/screenshot split and a numbered install block. The sections do not repeat one template.
- R-11 PASS: no border radius. The manual uses square rules and borders.
- R-15 PASS: the CTAs are specific: "Read the client guide" and "Plugin guide".
- R-16 PASS: no banned buzzwords. The copy names protocol, ports, paths, commands and permissions.
- R-20 PASS: identity is a paper field manual with one oxide accent, a serif display voice and terminal plates. It does not look like a cloned SaaS landing page.
- R-21 PASS: the fixed light theme is a deliberate field-manual choice, documented in the CSS and README. There is no broken alternate theme because no toggle is shipped.
- R-29 PASS: two core colors (paper, ink), one accent (oxide) and a neutral rule. The code block is an ink field, not a fourth brand color.
- R-30 PASS: no popular product page is copied. The composition follows the content: manual sections, plates and a procedure.
- R-31 PASS: the CSS header and `site/README.md` give the reason for the palette, type split, screenshot treatment, offset shadow and composition.
- C-1 PASS: every visual decision has a written purpose.
- C-2 PASS: every interactive element is a working link; there are no buttons, forms or dead controls.
- C-3 PASS: every section maps to product content: screens, profiles, gifts, keys, plugins, install. There is no testimonial, pricing or FAQ filler.
- C-4 PASS: the layout was checked at four widths, the pages have no horizontal overflow, focus is visible, and all states that exist on a static site (default, hover, active, focus) are defined.
- C-5 PASS: the product shots, commands and facts are from the running client and the repository, not invented.

## Verification record

- `python` audit of all three pages: one h1, ordered headings, landmarks, unique titles, unique ids, complete alt text, dimensions, local links and anchors. Result: PASS on `index.html`, `docs.html`, `plugins.html`.
- Lighthouse on all three pages: accessibility 1.0, best practices 1.0, SEO 1.0, no failures.
- Chromium console: no errors; network: no failed requests.
- Layout audit at 390, 768, 1024 and 1440 CSS px: document scroll width equals the viewport at every width.
- `go test ./...`: all packages pass.
- Installed `igcli.exe` smoke test: own profile, gifts overlay and plugins menu open without a panic.
