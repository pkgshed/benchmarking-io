// The sidebar of the viewer: the open runs with everything that can be
// done to each, the settings of the view, and the sections of the page.
// It stays in view while the page scrolls, so it is the legend of every
// chart too. It collapses to a strip of run colours, which gives the
// charts the full width.
import { createSignal, For, onSettled, Show } from 'solid-js';
import * as format from '../format';
import { type RunIndex, runIndices } from '../model/access';
import { currentSection, sectionThreshold } from '../model/sections';
import { useReport } from '../state';
import { OpenArchivesButton } from './Archives';
import { Swatch } from './common';

/** A section of the page that the section list leads to. */
export interface Section {
  readonly id: string;
  readonly title: string;
}

/** How the run stands against the baseline, or what it is when it is alone. */
function RunStanding(props: { readonly run: RunIndex }) {
  const report = useReport();
  const score = () => report.model.comparison.scores[props.run];
  const isBetter = () => {
    const overall = score()?.overall;
    return format.isNumber(overall) && overall > 1;
  };
  return (
    <Show when={report.isComparison}>
      <Show
        when={props.run !== report.baseline}
        fallback={
          <p class="run-standing">
            <strong>Baseline</strong>, the others are compared with it
          </p>
        }
      >
        <p class="run-standing">
          <strong class={{ 'delta-up': isBetter() }}>{format.percent(score()?.overall)}</strong> of the baseline, over{' '}
          {score()?.entries ?? 0} tests
        </p>
      </Show>
    </Show>
  );
}

/** One open run: its colour and name, how it stands, and what can be done to it. */
function RunCard(props: { readonly run: RunIndex }) {
  const report = useReport();
  const run = () => report.model.runs[props.run];
  const isBaseline = () => props.run === report.baseline;
  // While the page names runs by something else, the card keeps the name in view.
  const context = () => {
    const current = run();
    if (!current) {
      return '';
    }
    const where = `${current.profile.name} profile, ${current.startedAt}`;
    return current.label === current.name ? where : `${current.name}, ${where}`;
  };
  return (
    <li
      class={['run-card', { 'is-focused': report.focusedRun() === props.run }]}
      onMouseEnter={() => report.focus(props.run)}
      onMouseLeave={() => report.focus(null)}
    >
      <button
        type="button"
        class="run-toggle"
        aria-pressed={report.isVisible(props.run) ? 'true' : 'false'}
        disabled={!report.isComparison}
        title={
          report.isComparison
            ? 'Show or hide this run in every chart and table. Alt-click shows only this run.'
            : undefined
        }
        onClick={(event) => report.toggleRun(props.run, event.altKey)}
        onFocus={() => report.focus(props.run)}
        onBlur={() => report.focus(null)}
      >
        <Swatch run={props.run} />
        <span class="run-name">{run()?.label}</span>
      </button>
      <RunStanding run={props.run} />
      <p class="run-context">{context()}</p>
      <div class="run-actions">
        <Show when={report.isComparison && !isBaseline()}>
          <button type="button" class="run-action" onClick={() => report.workspace.setBaseline(run()?.key ?? '')}>
            Make baseline
          </button>
        </Show>
        <button
          type="button"
          class="run-action"
          aria-label={`Remove ${run()?.label ?? 'the run'} from the page`}
          title="Remove from the page. The archive stays on disk."
          onClick={() => report.workspace.removeRun(run()?.key ?? '')}
        >
          Remove
        </button>
      </div>
    </li>
  );
}

/** The open runs, and the tile that adds more. */
function RunList() {
  const report = useReport();
  return (
    <section class="sidebar-group" aria-labelledby="sidebar-runs">
      <h2 class="sidebar-heading" id="sidebar-runs">
        {report.model.runs.length === 1 ? 'Run' : 'Runs'}
      </h2>
      <ul class="run-list">
        <For each={runIndices(report.model)}>{(run) => <RunCard run={run} />}</For>
        <li>
          <OpenArchivesButton class="add-runs">
            <span class="add-runs-title">+ Add runs</span>
            <span class="add-runs-hint">Open .diskbench.zip files, or drop them on the page</span>
          </OpenArchivesButton>
        </li>
      </ul>
    </section>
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
      <label class="sidebar-field">
        <span class="sidebar-label">Name runs by</span>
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

function PercentileSelect() {
  const report = useReport();
  return (
    <label class="sidebar-field">
      <span class="sidebar-label">Latency percentile</span>
      <select
        value={String(report.percentileIndex())}
        onChange={(event) => report.selectPercentile(Number(event.currentTarget.value))}
      >
        <For each={report.model.percentiles}>
          {(percentile, index) => <option value={String(index())}>{format.percentile(percentile)}</option>}
        </For>
      </select>
    </label>
  );
}

/** The settings that apply to every chart and table of the page. */
function ViewSettings() {
  return (
    <section class="sidebar-group" aria-labelledby="sidebar-view">
      <h2 class="sidebar-heading" id="sidebar-view">
        View
      </h2>
      <div class="view-fields">
        <NameBySelect />
        <PercentileSelect />
      </div>
    </section>
  );
}

const scrollTo = (id: string) => document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });

/** Whether the window shows the end of the page, give or take a pixel of rounding. */
const isAtEnd = (): boolean => window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;

/** The sections of the page. The list marks the one that the reader is at. */
function SectionList(props: { readonly sections: readonly Section[] }) {
  const [current, setCurrent] = createSignal(0);
  onSettled(() => {
    let frame = 0;
    const measure = () => {
      frame = 0;
      const tops = props.sections.map(
        (section) => document.getElementById(section.id)?.getBoundingClientRect().top ?? Number.POSITIVE_INFINITY,
      );
      setCurrent(currentSection(tops, sectionThreshold, isAtEnd()));
    };
    // One measurement per frame, however often the page scrolls.
    const schedule = () => {
      if (frame === 0) {
        frame = requestAnimationFrame(measure);
      }
    };
    window.addEventListener('scroll', schedule, { passive: true });
    window.addEventListener('resize', schedule);
    // The page grows when the report and its charts load, which moves the
    // sections without a scroll.
    const growth = new ResizeObserver(schedule);
    growth.observe(document.body);
    schedule();
    return () => {
      window.removeEventListener('scroll', schedule);
      window.removeEventListener('resize', schedule);
      growth.disconnect();
      cancelAnimationFrame(frame);
    };
  });
  return (
    <nav class="sidebar-group" aria-labelledby="sidebar-sections">
      <h2 class="sidebar-heading" id="sidebar-sections">
        Sections
      </h2>
      <ul class="section-list">
        <For each={props.sections}>
          {(section, index) => (
            <li>
              <button
                type="button"
                class="section-link"
                aria-current={current() === index() ? 'location' : undefined}
                onClick={() => scrollTo(section.id)}
              >
                {section.title}
              </button>
            </li>
          )}
        </For>
      </ul>
    </nav>
  );
}

/** The collapsed sidebar: one colour per run, which shows or hides it, and the button that adds runs. */
function SidebarStrip() {
  const report = useReport();
  return (
    <div class="sidebar-strip">
      <For each={runIndices(report.model)}>
        {(run) => (
          <button
            type="button"
            class="strip-run"
            aria-pressed={report.isVisible(run) ? 'true' : 'false'}
            aria-label={`Show or hide ${report.model.runs[run]?.label ?? 'the run'}`}
            title={report.model.runs[run]?.label}
            disabled={!report.isComparison}
            onClick={(event) => report.toggleRun(run, event.altKey)}
            onMouseEnter={() => report.focus(run)}
            onMouseLeave={() => report.focus(null)}
          >
            <Swatch run={run} />
          </button>
        )}
      </For>
      <OpenArchivesButton class="strip-add" ariaLabel="Add runs">
        +
      </OpenArchivesButton>
    </div>
  );
}

export function Sidebar(props: { readonly sections: readonly Section[] }) {
  const report = useReport();
  const collapsed = () => report.workspace.sidebarCollapsed();
  return (
    <aside class={['sidebar', { 'is-collapsed': collapsed() }]} aria-label="Runs and view settings">
      <button
        type="button"
        class="sidebar-collapse"
        aria-expanded={collapsed() ? 'false' : 'true'}
        aria-controls="sidebar-content"
        aria-label={collapsed() ? 'Expand the sidebar' : 'Collapse the sidebar'}
        title={collapsed() ? 'Expand the sidebar' : 'Collapse the sidebar, to give the charts the full width'}
        onClick={() => report.workspace.collapseSidebar(!collapsed())}
      >
        {collapsed() ? '»' : '«'}
      </button>
      <div class="sidebar-content" id="sidebar-content">
        <RunList />
        <Show when={report.model.runs.length > 0}>
          <ViewSettings />
          <SectionList sections={props.sections} />
        </Show>
      </div>
      <SidebarStrip />
    </aside>
  );
}
