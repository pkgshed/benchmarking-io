// The header of every page: its title, the links between the pages, and
// the theme switch.
import { For } from 'solid-js';
import * as format from '../format';
import { aboutPath, viewerPath } from '../routes';
import { useReport, useWorkspace } from '../state';
import type { ThemeChoice } from '../theme';

const themeChoices: readonly ThemeChoice[] = ['auto', 'light', 'dark'];

function ThemeSwitch() {
  const workspace = useWorkspace();
  return (
    <fieldset class="m-0 flex flex-none overflow-hidden rounded-lg border border-solid border-edge [min-inline-size:0] print:hidden">
      <legend class="sr-only">Colour theme</legend>
      <For each={themeChoices}>
        {(choice) => (
          <button
            type="button"
            class="cursor-pointer border-0 bg-transparent px-2.5 py-1 text-ink-2 aria-[pressed=true]:bg-wash aria-[pressed=true]:font-semibold aria-[pressed=true]:text-ink-1"
            aria-pressed={workspace.themeChoice() === choice ? 'true' : 'false'}
            onClick={() => workspace.chooseTheme(choice)}
          >
            {format.sentence(choice)}
          </button>
        )}
      </For>
    </fieldset>
  );
}

// The router marks the link of the open page with aria-current.
const pageLink =
  'border-b-2 border-b-solid border-b-transparent px-0.5 py-1 text-ink-2 no-underline hover:text-ink-1 aria-[current=page]:border-b-focus aria-[current=page]:text-ink-1';

/** The links between the pages. */
function PageNav() {
  return (
    <nav class="flex gap-3 print:hidden" aria-label="Pages">
      <a href={viewerPath} class={pageLink}>
        Viewer
      </a>
      <a href={aboutPath} class={pageLink}>
        About
      </a>
    </nav>
  );
}

/** The header of a page: its title, the links between the pages, and the theme switch. */
export function PageHeader(props: { readonly title: string; readonly subtitle: string }) {
  return (
    <header class="mx-auto flex max-w-[var(--page-width)] items-start justify-between gap-4 px-6 pt-7 pb-4 max-[640px]:px-3.5">
      <div>
        <h1>{props.title}</h1>
        <p class="mt-1 text-ink-2">{props.subtitle}</p>
      </div>
      <div class="flex items-center gap-4">
        <PageNav />
        <ThemeSwitch />
      </div>
    </header>
  );
}

export function Masthead() {
  const report = useReport();
  const subtitle = () => {
    const { model } = report;
    if (model.runs.length === 0) {
      return 'Open diskbench run archives to view and compare them.';
    }
    return report.isComparison
      ? `${model.runs.length} runs, compared with ${model.runs[report.baseline]?.label ?? ''}`
      : `${model.runs[0]?.profile.name ?? ''} profile on ${model.runs[0]?.target.path ?? ''}`;
  };
  return <PageHeader title={report.model.title} subtitle={subtitle()} />;
}
