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
    <fieldset class="theme-switch">
      <legend class="visually-hidden">Colour theme</legend>
      <For each={themeChoices}>
        {(choice) => (
          <button
            type="button"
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

/** The links between the pages. The router marks the link of the open page. */
function PageNav() {
  return (
    <nav class="page-nav" aria-label="Pages">
      <a href={viewerPath}>Viewer</a>
      <a href={aboutPath}>About</a>
    </nav>
  );
}

/** The header of a page: its title, the links between the pages, and the theme switch. */
export function PageHeader(props: { readonly title: string; readonly subtitle: string }) {
  return (
    <header class="masthead">
      <div class="masthead-text">
        <h1>{props.title}</h1>
        <p class="subtitle">{props.subtitle}</p>
      </div>
      <div class="masthead-tools">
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
