// Small pieces shared by the report sections.
import type { JSX } from '@solidjs/web';
import { Show } from 'solid-js';
import type { RunIndex } from '../model/access';
import { useReport } from '../state';
import { runColourVariable } from '../theme';

/**
 * A square in the run's colour. Text next to it names the run. A hollow
 * square marks a run that is hidden.
 */
export function Swatch(props: { readonly run: RunIndex; readonly hollow?: boolean }) {
  const report = useReport();
  const slot = () => report.model.runs[props.run]?.slot ?? props.run;
  return (
    <span
      class={[
        'inline-block size-3 flex-none rounded-[3px]',
        props.hollow ? 'bg-transparent shadow-[inset_0_0_0_2px_var(--swatch)]' : 'bg-[var(--swatch)]',
      ]}
      style={{ '--swatch': runColourVariable(slot()) }}
      aria-hidden="true"
    />
  );
}

export function RunCell(props: { readonly run: RunIndex }) {
  const report = useReport();
  return (
    <span class="inline-flex items-center gap-1.5">
      <Swatch run={props.run} />
      {report.model.runs[props.run]?.label}
    </span>
  );
}

/**
 * Status notices pair their colour with an icon and words, so the
 * colour never carries the meaning alone.
 */
export function Notice(props: {
  readonly kind: 'warning' | 'critical';
  readonly title: string;
  readonly children?: JSX.Element;
}) {
  return (
    <div
      class="mt-3 flex items-start gap-2 rounded-lg border border-solid border-edge bg-surface px-3 py-2.5"
      role={props.kind === 'critical' ? 'alert' : undefined}
    >
      <span
        class={[
          'inline-grid size-4.5 flex-none place-items-center rounded-full text-[12px] font-bold',
          props.kind === 'critical' ? 'bg-critical text-[#ffffff]' : 'bg-warning text-[#0b0b0b]',
        ]}
        aria-hidden="true"
      >
        {props.kind === 'critical' ? '!' : 'i'}
      </span>
      <p>
        <strong class="font-semibold">{props.title}</strong>
        <Show when={props.children}> {props.children}</Show>
      </p>
    </div>
  );
}

/** Table row handlers that highlight the row's run everywhere. */
export function focusHandlers(run: RunIndex) {
  const report = useReport();
  return {
    onMouseEnter: () => report.focus(run),
    onMouseLeave: () => report.focus(null),
  };
}

const slug = (text: string): string =>
  text
    .replace(/[^a-z0-9]+/gi, '-')
    .replace(/^-|-$/g, '')
    .toLowerCase();

export const cardId = (testId: string): string => `test-${slug(testId)}`;
export const categoryId = (category: string): string => `category-${slug(category)}`;

/** Scrolls to a test card and flashes its outline. */
export function jumpToTest(testId: string): void {
  const card = document.getElementById(cardId(testId));
  if (!card) {
    return;
  }
  card.scrollIntoView({ behavior: 'smooth', block: 'start' });
  card.classList.add('is-flashing');
  setTimeout(() => card.classList.remove('is-flashing'), 1600);
}
