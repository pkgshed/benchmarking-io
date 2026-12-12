// The masthead and the control row. The controls scope every chart and
// table below them, so the row stays in view while scrolling.
import { For, Show } from 'solid-js';
import * as format from '../format';
import { type RunIndex, runIndices } from '../model/access';
import { aboutPath, viewerPath } from '../routes';
import { useReport, useWorkspace } from '../state';
import type { ThemeChoice } from '../theme';
import { OpenArchivesButton } from './Archives';
import { Swatch } from './common';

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

function RunChip(props: { readonly run: RunIndex }) {
  const report = useReport();
  const run = () => report.model.runs[props.run];
  return (
    <span class={['run-chip', { 'is-focused': report.focusedRun() === props.run }]}>
      <button
        type="button"
        class="run-toggle"
        aria-pressed={report.isVisible(props.run) ? 'true' : 'false'}
        disabled={!report.isComparison}
        title={report.isComparison ? 'Show or hide this run everywhere. Alt-click shows only this run.' : undefined}
        onClick={(event) => report.toggleRun(props.run, event.altKey)}
        onMouseEnter={() => report.focus(props.run)}
        onMouseLeave={() => report.focus(null)}
        onFocus={() => report.focus(props.run)}
        onBlur={() => report.focus(null)}
      >
        <Swatch run={props.run} />
        {run()?.label}
        <Show when={report.isComparison && props.run === report.baseline}>
          <span class="baseline-tag">(baseline)</span>
        </Show>
      </button>
      <button
        type="button"
        class="run-remove"
        aria-label={`Remove ${run()?.label ?? 'run'} from the page`}
        title="Remove from the page. The run stays on disk."
        onClick={() => report.workspace.removeRun(run()?.key ?? '')}
      >
        ×
      </button>
    </span>
  );
}

function BaselineSelect() {
  const report = useReport();
  return (
    <Show when={report.isComparison}>
      <label class="control">
        <span class="control-label">Baseline</span>
        <select
          value={report.model.runs[report.baseline]?.key ?? ''}
          onChange={(event) => report.workspace.setBaseline(event.currentTarget.value)}
        >
          <For each={report.model.runs}>{(run) => <option value={run.key}>{run.label}</option>}</For>
        </select>
      </label>
    </Show>
  );
}

/**
 * Chooses what the page calls its runs: their names, or an attribute in
 * which they differ, such as the I/O engine. The menu is absent while
 * the runs differ in nothing.
 */
function NameBySelect() {
  const report = useReport();
  return (
    <Show when={report.isComparison && report.model.nameOptions.length > 0}>
      <label class="control">
        <span class="control-label">Name runs by</span>
        <select
          value={report.model.nameBy ?? ''}
          onChange={(event) => report.workspace.chooseNameBy(event.currentTarget.value || null)}
        >
          <option value="">Name</option>
          <For each={report.model.nameOptions}>{(option) => <option value={option.id}>{option.title}</option>}</For>
        </select>
      </label>
    </Show>
  );
}

export interface Section {
  readonly id: string;
  readonly title: string;
}

export function Controls(props: { readonly sections: readonly Section[] }) {
  const report = useReport();
  const scrollTo = (id: string) => document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  return (
    <div class="controls">
      <fieldset class="control">
        <legend class="visually-hidden">Runs shown in every chart</legend>
        <span class="control-label" aria-hidden="true">
          {report.model.runs.length === 1 ? 'Run' : 'Runs'}
        </span>
        <For each={runIndices(report.model)}>{(run) => <RunChip run={run} />}</For>
        <OpenArchivesButton />
      </fieldset>
      <BaselineSelect />
      <NameBySelect />
      <Show when={report.model.runs.length > 0}>
        <label class="control">
          <span class="control-label">Latency percentile</span>
          <select
            value={String(report.percentileIndex())}
            onChange={(event) => report.selectPercentile(Number(event.currentTarget.value))}
          >
            <For each={report.model.percentiles}>
              {(percentile, index) => <option value={String(index())}>{format.percentile(percentile)}</option>}
            </For>
          </select>
        </label>
        <nav class="control jump" aria-label="Sections">
          <span class="control-label">Go to</span>
          <select onChange={(event) => scrollTo(event.currentTarget.value)}>
            <For each={props.sections}>{(section) => <option value={section.id}>{section.title}</option>}</For>
          </select>
        </nav>
      </Show>
    </div>
  );
}
