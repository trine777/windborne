# Self-contained HTML deck craft rules (quality source, self-written, rev 2)

> Rev 2 (2026-06-12) of the ops-intake ore `html-deck-craft-001` (material `eae74168` in the
> v3 forge run). Revision per diff-report A-4: rule 6 previously said "system font stack only",
> which mis-bound the zero-external-request ENGINEERING constraint into a font AESTHETIC
> constraint and locked out display typography. Rev 2 separates them. The original rev-1 body
> lived only in the forge session DB (test stack, torn down); this file is the durable canon.

Engineering rules for a finished, presentation-ready deck delivered as one HTML file:

1. Single self-contained file: all CSS inline or in one `<style>` block; zero external requests
   (no CDN, no remote fonts/images/scripts); images, if any, inlined as data URIs.
2. One `<section>` per slide; keyboard navigation (arrow keys / space) with plain inline JS;
   a visible slide counter.
3. Speaker notes per slide in `<aside class="notes">`, hidden in presentation view, readable
   in the document flow when printed or opened as a page.
4. Print/PDF path works: `@media print` lays slides out one per page, backgrounds preserved
   via `print-color-adjust: exact`.
5. File size under 500KB unless inlined images justify more; no dead CSS frameworks pasted in.
6. Font strategy under the zero-external-request constraint (rev 2): remote font fetching stays
   forbidden, but that is an engineering rule, not an aesthetic one. Allowed and encouraged:
   (a) a deliberately chosen local font stack with a serif or distinctive display face first
   ("Georgia, 'Times New Roman', serif" or platform display faces) so titles do not default to
   UI-sans sameness; (b) subsetted fonts embedded as data-URI `@font-face` when the budget of
   rule 5 allows; (c) the generic system stack as the BODY fallback, not the display choice.
7. Accessibility floor: real text (no text-in-image), heading hierarchy per slide, contrast
   >= 4.5:1 for body text, focus-visible styles for the navigation.
8. Works from `file://` with no server; no console errors in a fresh browser profile.
