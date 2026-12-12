// The styles of the viewer page. Components carry UnoCSS utilities. The
// shortcuts below name the parts that several components share, such as
// cards and data tables. The colours are the CSS variables of
// src/base.css, which switch with the theme and which the charts read at
// runtime.
//
// The wind4 preset follows the syntax of Tailwind CSS 4. Its reset is
// off: the page sets its own element defaults in src/base.css, among
// them the font of buttons. Without the reset, a border utility sets no
// border style, so every border names its style.
import presetWind4 from '@unocss/preset-wind4';
import { defineConfig } from 'unocss';

/** The rules of a data table, on its rows and cells. */
const dataTable = [
  'w-full border-collapse text-[0.9em] tabular-nums',
  // Every cell: left-aligned, spaced, and ruled below.
  '[&_th]:text-left [&_th]:align-top [&_th]:py-1.25 [&_th]:pr-2.5 [&_th]:pl-0',
  '[&_th]:border-b [&_th]:border-b-solid [&_th]:border-b-grid',
  '[&_td]:text-left [&_td]:align-top [&_td]:py-1.25 [&_td]:pr-2.5 [&_td]:pl-0',
  '[&_td]:border-b [&_td]:border-b-solid [&_td]:border-b-grid',
  '[&_th]:font-semibold [&_th]:text-ink-2',
  // Numbers align right, and the selected percentile is tinted.
  '[&_.number]:text-right [&_.is-selected-percentile]:bg-wash',
  // The row of the run in focus, and the rows in which compared runs differ.
  '[&_tr.is-focused_td]:bg-wash',
  '[&_tr.differs_th]:bg-wash [&_tr.differs_td]:bg-wash [&_tr.differs_th]:text-ink-1',
  // The heading row of a group of rows.
  '[&_tr.group-head_th]:pt-3.5 [&_tr.group-head_th]:text-ink-1',
];

export default defineConfig({
  presets: [presetWind4({ preflights: { reset: false } })],
  theme: {
    colors: {
      chrome: 'var(--chrome)',
      page: 'var(--page)',
      surface: 'var(--surface)',
      ink: { 1: 'var(--ink-1)', 2: 'var(--ink-2)' },
      grid: 'var(--grid)',
      axis: 'var(--axis)',
      edge: 'var(--border)',
      wash: 'var(--wash)',
      focus: 'var(--focus)',
      good: 'var(--good-ink)',
      critical: 'var(--critical)',
      warning: 'var(--warning)',
    },
    font: { mono: 'ui-monospace, monospace' },
  },
  shortcuts: {
    // The area below the app bar holds islands: framed panels on the
    // chrome, with small even gaps between them. The panel holds the
    // content of a page, and in the viewer the sidebar is an island
    // beside it.
    'page-frame': 'mx-auto max-w-[var(--page-width)] px-[var(--island-gap)] pb-[var(--island-gap)]',
    island: 'rounded-xl border border-solid border-edge bg-page',
    panel: 'island min-w-0 px-7 pt-6 pb-2 max-[640px]:px-4 print:border-0 print:p-0',
    // What a link scrolls to stays clear of the app bar.
    'below-bar': 'scroll-mt-[calc(var(--bar-height)+16px)]',
    // A section of a page, and its heading with a description below it.
    'page-section': 'mt-10 below-bar',
    'section-head': 'mb-3 [&_p]:mt-1 [&_p]:max-w-[80ch] [&_p]:text-ink-2',
    card: 'mt-4 below-bar rounded-xl border border-solid border-edge bg-surface p-5 print:break-inside-avoid',
    'card-description': 'mt-1.5 max-w-[90ch] text-ink-2',
    // Running text with links.
    prose: '[&_p]:mt-2 [&_p]:max-w-[80ch] [&_a]:text-focus',
    // A card flashes when a link jumps to it; jumpToTest sets the class.
    'is-flashing': 'shadow-[0_0_0_2px_var(--focus)] [transition:box-shadow_0.2s]',
    // The note after a caption, such as "higher is better".
    'caption-note': 'font-normal text-ink-2',
    // Charts side by side where they fit, one per row on a phone.
    'chart-grid':
      'mt-4 grid grid-cols-[repeat(auto-fit,minmax(380px,1fr))] gap-x-6 gap-y-4 max-[640px]:grid-cols-[1fr]',
    'chart-grid-single': 'mt-4 grid grid-cols-[1fr] gap-x-6 gap-y-4',
    // Timelines come in pairs: throughput beside latency for one direction.
    'chart-grid-pairs':
      'mt-4 grid grid-cols-[repeat(2,minmax(0,1fr))] gap-x-6 gap-y-4 max-[640px]:grid-cols-[1fr]',
    'table-scroll': 'mt-3 overflow-x-auto',
    'data-table': dataTable.join(' '),
    // A details element that holds the data of a chart or a card.
    'data-view': 'mt-3.5 [&_summary]:cursor-pointer [&_summary]:text-ink-2',
    'toolbar-button':
      'inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-solid border-edge bg-surface px-2.5 py-0.75 text-ink-1 hover:bg-wash',
  },
});
