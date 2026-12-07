# Finding from downstream modules:

- **HTML list marker defaults implemented (2026-12-07):** `ol` defaults to `decimal`; `ul` and `menu` use `disc`, `circle`, or `square` according to supported list ancestry. Local UA declarations precede implicit inheritance; author declarations and CSS-wide keywords retain their semantics, and CSS initial remains `disc`. Focused regressions cover mixed nesting, descendant inheritance, detached roots, configured defaults, and all declaration paths. See [the supported scope](architecture.md#html-list-marker-defaults).
- **List-style profile implemented (2026-12-07):** the shorthand and its three longhands share validation before duplicate reduction. Expansion preserves resets, inheritance, declaration order, and importance. Named/custom counter styles, quoted strings, position keywords, and `none` are supported; URL images and functional forms are deferred. Focused parser and three-route cascade regressions cover the agreed scope. See [the supported profile](architecture.md#list-style-shorthand).
- **List-style review fixes (2026-12-07):** quoted tabs/controls and escaped or non-ASCII whitespace in custom names now survive value parsing and native inspection. Effective resolution no longer mistakes custom names for CSS-wide keywords through Unicode trimming/case conversion. Escaped `!important` is recognized by native inspection. Focused regressions include source locations and following declarations. The legacy douceur parser remains in place by agreement; its input limitations and compatible hex-escape spellings are documented in the profile.
- **DOM-03 resolved (2026-11-22):** border/side shorthands and solid-background forms expand with omitted-component resets, including border-image reset-only properties. Unsupported richer forms are diagnosed before cascade reduction. See [the supported scope](architecture.md#border-and-solid-background-shorthands-dom-03).
- **DOM-02 resolved (2026-11-22):** checked box lengths, colors, flow names, keywords and effective borders are available. Supported declaration values are validated before duplicate/cascade reduction, with DOM-01 source diagnostics retained. See [the supported scope](architecture.md#checked-box-values-and-defaults-dom-02).

- **Font metadata resolved (2026-11-11):** font-family, font-size, font-weight, font-style, and unicode-bidi now have registry entries in Text. The four font properties inherit; unicode-bidi does not. Initial values are serif (this module’s UA choice), medium, normal, normal, and normal respectively. Regression tests cover defaults, overrides, inheritance and explicit keywords. Downstream metadata fallbacks can now be reassessed; font selection, relative sizing, weight computation and bidi processing still require downstream handling.
- **Style extraction resolved (2026-11-11):** ExtractStyleElementsWithError recursively scans any subtree, concatenates complete descendant text for each style element, and returns successful sheets plus joined node-specific parse errors. FromHTMLParseTreeWithError propagates failures. Downstream recursive/error-reporting code can be reassessed against these APIs; the legacy extraction wrapper intentionally discards errors.
- **CSS absolute units resolved (2026-11-11):** shared PX and PT constants and both parsers now use 96 px/in and 72 pt/in. DU remains 1/65536 of a CSS point. Metric parsing uses exact inch ratios before rounding. This removes the absolute-unit mismatch; downstream parent/root-relative computation remains necessary.
- **Inline display defaults resolved (2026-11-11):** supported phrasing/replaced elements now default to inline, with explicit block, list, table, control, and non-rendered element defaults. Unknown/custom elements also fall back to inline. Regression tests cover direct defaults and computed-style overrides. Downstream supported-element checks still matter: a display default is not evidence of layout support for that element.



# Reconciliation of the root README TODOs

Checked 2026-11-10 against `4b7dda6`. Most comments still exist, but presence of a
TODO is not evidence of priority or an adequate description of the remaining work.
Use symbols and files below rather than historical line numbers.

| Original item | Current status | Suggested disposition |
| --- | --- | --- |
| `dom.go:302` pseudo-elements | Still open: `computedStyles` has no pseudo-element selector argument or model | Feature backlog; after safe property resolution |
| `dimen/dimen.go:66` image.Point methods | Still open; `Point` has `Shift`, but no broader parity goal is defined | Low priority; specify actual client geometry needs |
| `style/defaults.go:66` user-agent defaults | Resolved for supported properties: shared metadata, element defaults, and correctly grouped overrides | Broader CSS property coverage remains open |
| `style/defaults.go:182` transparent background | DOM-02 resolves the registry default to transparent and provides checked sRGB/currentcolor access | Verify transparency in downstream renderers; legacy conversion helpers retain sentinel compatibility |
| `style/defaults.go:221` position | Historical commented-out `Background` type, removed during registry consolidation | Archive as design history; do not confuse it with active position helper defects |
| `style/cssom/cssom.go:495` pipeline overlap | Still open in `CSSOM.Style`; construction and styling remain separate synchronized passes | Defer until correctness and parent/group ordering invariants are tested |
| `style/cssom/cssom.go:664` node path | `nodePath` still provides only a short label | Low priority diagnostic enhancement |
| `style/convert.go:5` palette | Resolved: standard palette and common CSS color formats, with ParseColor errors | Advanced/context-dependent color formats remain open |
| `style/css/option.go.refact:174` options | In inactive refactoring source, excluded from the build | Archive or remove once useful design material has been identified |
| `style/css/option.go.refact:486` bidi variants | Also inactive; not an implemented bidirectional-text feature | Move to an explicit future scope decision if clients need it |

The root README does not capture the highest-impact current work: unsafe ancestor
lookup, fresh map initialization, empty attribute maps, empty style extraction,
dimension/position misclassification, or declaration/scoping defects. See the
[quality review](quality.md) for evidence and acceptance criteria. Its A1–A5 accessor
failures (ancestor lookup, group absence, fresh maps, and empty attribute maps) are
now resolved with focused regression tests. Empty-style extraction and missing
head/body handling, dimension/position variant matching, and percentage parsing
are also resolved. The mixed-child `Children()` length/typed-nil bug is fixed
and regression-tested. Margin and border-radius expansion are also corrected;
the other findings remain open.

Other documentation drift: `AGENTS.md` says there is no module manifest and only
an initial commit; both are outdated. Package comments mention old tree/builder
interfaces and a `creator` argument no longer accepted by `CSSOM.Style`.
`ChildNodes` promises a live list but constructs a snapshot. Dependency descriptions
omit libraries now in `go.mod`. Update these comments with the corresponding API
repairs so the intended contracts and implementation stay aligned.

Follow-up 2026-11-11: inline quoted-value parsing, duplicate declaration selection,
`!important`, and value-case preservation are resolved. Stylesheet-adapter
duplicate handling is also resolved: importance and winner source order are
preserved, including shorthand/longhand conflicts, with regression coverage.

`RegisterCompoundSplitter` is also resolved: its pointer receiver retains custom
splitters for subsequent styling. See the quality review for method-set compatibility.

Subtree scope propagation is resolved: registered sheets reach descendants while
inline declarations remain local. Nested scope ordering is documented and tested.

Property metadata and inherit/initial/unset resolution are now consolidated and
regression-tested (2026-11-11); see the quality review for supported-subset limits.

The `word-wrap` alias now shares canonical `overflow-wrap` storage and metadata.
Inline and stylesheet declarations compete as one property using declaration order
and importance; both lookup names work. Property enumeration uses `overflow-wrap`.
Focused alias regressions were added on 2026-11-11.

Dimension parsing now supports signed decimal values and checked scaling with
half-away-from-zero rounding. RelativeValue exposes fractional font/viewport
magnitudes. Overflow and fractional regression tests were added (2026-11-11).

Table defaults resolve through css.GetDisplay to distinct InternalRole values.
The old bitmask API is removed (2026-11-16); table layout remains downstream.
