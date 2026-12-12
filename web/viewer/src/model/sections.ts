// Which section of the page its reader is at, for the section list of
// the sidebar. The page measures where its sections are, and this
// decides, so the decision is tested without a DOM.

/** How far below the top of the window a section counts as reached, in pixels. */
export const sectionThreshold = 96;

/**
 * Picks the section that the reader is at: the last one whose top has
 * scrolled above the threshold. tops are the distances of the sections
 * from the top of the window, in page order; a section that the page
 * has not drawn yet is at infinity. At the end of the page the last
 * section counts, because a short last section never scrolls up to the
 * threshold. Before any section, the first counts.
 */
export function currentSection(tops: readonly number[], threshold: number, atEnd: boolean): number {
  if (tops.length === 0) {
    return 0;
  }
  if (atEnd) {
    return tops.length - 1;
  }
  return tops.reduce((reached, top, index) => (top <= threshold ? index : reached), 0);
}
