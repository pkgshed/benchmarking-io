// The anchors of a report, which name its parts in the address of the
// page: one per test category, such as random-performance, and one per
// test card, such as random-performance--4-kib-random-write-qd32. An
// anchor reads as the titles on the page, so a link says where it leads.
// A double dash parts the category from the test, because the words of a
// title never hold one.
import type { CategoryModel } from './generated';
import type { TestModel } from './view';

/** The id of a part of the report, for its element and for links to it. */
export type Anchor = string & { readonly __brand: 'Anchor' };

/** The anchors of a report, by category id and by test id. */
export interface Anchors {
  readonly categories: ReadonlyMap<string, Anchor>;
  readonly tests: ReadonlyMap<string, Anchor>;
  /** The anchors of the test cards, which a link rings when it arrives. */
  readonly cards: ReadonlySet<Anchor>;
}

/**
 * The ids that the page gives its other parts: the main element, the
 * sections that every report has, and the groups of the sidebar. No
 * anchor takes one, so a suite with a category called Overview still
 * gets a link of its own.
 */
const pageIds: readonly string[] = [
  'report',
  'overview',
  'conclusion',
  'run-details',
  'sidebar-runs',
  'sidebar-view',
  'sidebar-sections',
  'sidebar-content',
];

/**
 * The words of a title for an anchor: its letters and digits, of any
 * script, in lowercase, with one dash for each run of anything else.
 */
const wordsOf = (text: string): string =>
  text
    .normalize('NFKC')
    .toLowerCase()
    .replace(/[^\p{L}\p{M}\p{N}]+/gu, '-')
    .replace(/^-|-$/g, '');

/**
 * Gives each item in turn the first of its name, name-2, name-3, and so
 * on that no earlier item and none of the taken ids has.
 */
function distinct<T>(
  items: readonly T[],
  nameOf: (item: T) => string,
  taken: readonly string[],
): { readonly item: T; readonly anchor: Anchor }[] {
  const used = new Set(taken);
  return items.map((item) => {
    const name = nameOf(item);
    let anchor = name;
    for (let count = 2; used.has(anchor); count += 1) {
      anchor = `${name}-${count}`;
    }
    used.add(anchor);
    return { item, anchor: anchor as Anchor };
  });
}

/**
 * Gives each category of a report, and each test that a category shows,
 * an anchor of its own. The anchors follow the order of the page, so the
 * same report always gets the same anchors. A title without letters or
 * digits gives way to the id.
 */
export function anchorsOf(
  categories: readonly Pick<CategoryModel, 'id' | 'title' | 'tests'>[],
  tests: readonly Pick<TestModel, 'id' | 'title'>[],
): Anchors {
  const titles = new Map(tests.map((test) => [test.id, test.title]));
  const sections = distinct(
    categories,
    (category) => wordsOf(category.title) || wordsOf(category.id) || 'category',
    pageIds,
  );
  const shown = sections.flatMap(({ item: category, anchor: section }) =>
    category.tests.filter((id) => titles.has(id)).map((id) => ({ id, section })),
  );
  const cards = distinct(
    shown,
    (card) => `${card.section}--${wordsOf(titles.get(card.id) ?? '') || wordsOf(card.id) || 'test'}`,
    [],
  );
  return {
    categories: new Map(sections.map(({ item, anchor }) => [item.id, anchor])),
    tests: new Map(cards.map(({ item, anchor }) => [item.id, anchor])),
    cards: new Set(cards.map(({ anchor }) => anchor)),
  };
}
