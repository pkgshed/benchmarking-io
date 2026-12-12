// The address of the page names the part of the report that a link leads
// to, by its anchor, such as #random-performance--4-kib-random-write-qd32.
// The router follows such links: it changes the address, scrolls to the
// part, and scrolls back to where the reader was on Back. This module
// adds what the router leaves out.
//
// - A link to the address that the page is at already changes nothing
//   for the router, so the page scrolls there itself, as a browser does.
// - A test card that a link leads to rings for a moment, so the reader
//   sees where the link led.
// - A shared address names a part of a report that exists only once its
//   reader opens the archives, so the page goes there when the report
//   first shows.

/** How long a card that a link led to stays ringed, in milliseconds. */
const ringDuration = 1600;

/** The anchor that the address of the page names; empty when it names none. */
function currentAnchor(): string {
  try {
    return decodeURIComponent(window.location.hash.slice(1));
  } catch {
    // A malformed escape names no part of the page.
    return '';
  }
}

/** Rings the card of an anchor for a moment, if the anchor names a card. */
function ring(anchor: string, cards: ReadonlySet<string>): void {
  const card = cards.has(anchor) ? document.getElementById(anchor) : null;
  if (!card) {
    return;
  }
  card.classList.add('is-flashing');
  setTimeout(() => card.classList.remove('is-flashing'), ringDuration);
}

/** Scrolls to the part that an anchor names and rings it if it's a card. */
function show(anchor: string, cards: ReadonlySet<string>): void {
  document.getElementById(anchor)?.scrollIntoView({ block: 'start' });
  ring(anchor, cards);
}

/**
 * The anchor of the link within the page that a click follows, or null
 * for any other click. A click with a modifier key or another button
 * opens the link elsewhere, so it doesn't count.
 */
function followedAnchor(event: MouseEvent): string | null {
  const isPlain = event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
  if (!isPlain || event.defaultPrevented || !(event.target instanceof Element)) {
    return null;
  }
  const href = event.target.closest('a')?.getAttribute('href') ?? '';
  if (!href.startsWith('#')) {
    return null;
  }
  try {
    return decodeURIComponent(href.slice(1));
  } catch {
    return null;
  }
}

/**
 * Completes the links within the page that the router follows: a link to
 * the address that the page is at scrolls there, and a link to a card
 * rings it. cards holds the anchors of the cards. Returns the function
 * that stops.
 */
export function completePageLinks(cards: ReadonlySet<string>): () => void {
  // The listener captures the click before the router hears it, and
  // leaves the click to the router.
  const onClick = (event: MouseEvent) => {
    const anchor = followedAnchor(event);
    if (anchor === null) {
      return;
    }
    if (anchor === currentAnchor()) {
      show(anchor, cards);
      return;
    }
    ring(anchor, cards);
  };
  document.addEventListener('click', onClick, true);
  return () => document.removeEventListener('click', onClick, true);
}

/**
 * Goes to the part that an anchor names, as a link to it does. navigate
 * changes the address through the router.
 */
export function goTo(anchor: string, cards: ReadonlySet<string>, navigate: (to: string) => void): void {
  if (anchor === currentAnchor()) {
    show(anchor, cards);
    return;
  }
  navigate(`#${anchor}`);
  ring(anchor, cards);
}

// Whether a report has shown in this page yet. Only the first showing
// follows the address: later ones come from runs that the reader adds or
// removes, and the reader is somewhere else on the page by then.
let reportShown = false;

/** Goes to the part that the address names, the first time a report shows. */
export function arriveAtAddress(cards: ReadonlySet<string>): void {
  if (reportShown) {
    return;
  }
  reportShown = true;
  const anchor = currentAnchor();
  if (anchor !== '') {
    show(anchor, cards);
  }
}
