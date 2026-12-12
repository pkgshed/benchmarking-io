// The sidebar of the viewer: the open runs with everything that can be
// done to each, the settings of the view, and the sections of the page.
// It stays in view while the page scrolls, so it is the legend of every
// chart too. It collapses to a strip of run colours, which gives the
// charts the full width.
import Eye from '@lucide/solid/icons/eye';
import EyeOff from '@lucide/solid/icons/eye-off';
import Flag from '@lucide/solid/icons/flag';
import Focus from '@lucide/solid/icons/focus';
import PanelLeftClose from '@lucide/solid/icons/panel-left-close';
import PanelLeftOpen from '@lucide/solid/icons/panel-left-open';
import Plus from '@lucide/solid/icons/plus';
import X from '@lucide/solid/icons/x';
import { createSignal, For, onSettled, Show } from 'solid-js';
import * as format from '../format';
import { type RunIndex, runIndices } from '../model/access';
import { currentSection, sectionThreshold } from '../model/sections';
import { type ReportState, useReport } from '../state';
import { createArchivePicker, OpenArchivesButton } from './Archives';
import { Swatch } from './common';
import { type Action, ActionMenu, Choice, HintedButton, iconButton, iconSize, type Option } from './ui';

/** A section of the page that the section list leads to. */
export interface Section {
  readonly id: string;
  readonly title: string;
}

const sidebarHeading = 'mb-2 text-[0.78rem] font-semibold uppercase tracking-[0.06em] text-ink-2';

// A wide window shows the sidebar beside the report, a narrow one above it.
const narrow = {
  runList: 'max-[900px]:grid-cols-[repeat(auto-fill,minmax(220px,1fr))]',
  viewFields: 'max-[900px]:flex max-[900px]:flex-wrap max-[900px]:gap-x-4',
  field: 'max-[900px]:min-w-[200px]',
  sectionList: 'max-[900px]:flex max-[900px]:flex-wrap max-[900px]:gap-y-1',
  sectionLink: 'max-[900px]:w-auto',
};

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
          <p class="text-[0.88em] text-ink-2">
            <strong class="text-ink-1">Baseline</strong>, the others are compared with it
          </p>
        }
      >
        <p class="text-[0.88em] text-ink-2">
          <strong class={isBetter() ? 'text-good' : 'text-ink-1'}>{format.percent(score()?.overall)}</strong> of the
          baseline, over {score()?.entries ?? 0} tests
        </p>
      </Show>
    </Show>
  );
}

/** What can be done to a run, in the menu of its card. */
function runActions(report: ReportState, run: RunIndex): Action[] {
  const key = report.model.runs[run]?.key ?? '';
  const isVisible = report.isVisible(run);
  const { isComparison } = report;
  const entries: (Action & { readonly offered: boolean })[] = [
    {
      // The last run in view stays in view.
      offered: isComparison && isVisible && report.visibleRuns().length > 1,
      label: 'Hide this run',
      icon: () => <EyeOff size={iconSize} />,
      perform: () => report.toggleRun(run, false),
    },
    {
      offered: isComparison && !isVisible,
      label: 'Show this run',
      icon: () => <Eye size={iconSize} />,
      perform: () => report.toggleRun(run, false),
    },
    {
      offered: isComparison,
      label: 'Show only this run',
      icon: () => <Focus size={iconSize} />,
      perform: () => report.toggleRun(run, true),
    },
    {
      offered: isComparison && run !== report.baseline,
      label: 'Make baseline',
      icon: () => <Flag size={iconSize} />,
      perform: () => report.workspace.setBaseline(key),
    },
    {
      offered: true,
      label: 'Remove from the page',
      icon: () => <X size={iconSize} />,
      perform: () => report.workspace.removeRun(key),
    },
  ];
  return entries.filter((entry) => entry.offered);
}

/** One open run: its colour and name, how it stands, and the menu of what can be done to it. */
function RunCard(props: { readonly run: RunIndex }) {
  const report = useReport();
  const run = () => report.model.runs[props.run];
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
      class={[
        'grid gap-0.75 rounded-[10px] border border-solid border-edge px-3 py-2.5',
        report.focusedRun() === props.run ? 'bg-wash' : 'bg-surface',
      ]}
      onMouseEnter={() => report.focus(props.run)}
      onMouseLeave={() => report.focus(null)}
    >
      <div class="flex items-start justify-between gap-2">
        <button
          type="button"
          // A hidden run keeps its card, struck through and with a hollow colour.
          class="flex min-h-7 flex-1 cursor-pointer items-center gap-2 border-0 bg-transparent p-0 text-left font-semibold text-ink-1 disabled:cursor-default aria-[pressed=false]:text-ink-2 aria-[pressed=false]:line-through"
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
          <Swatch run={props.run} hollow={!report.isVisible(props.run)} />
          <span class="wrap-anywhere">{run()?.label}</span>
        </button>
        <ActionMenu label={`Actions for ${run()?.label ?? 'the run'}`} actions={runActions(report, props.run)} />
      </div>
      <RunStanding run={props.run} />
      <p class="text-[0.88em] text-ink-2">{context()}</p>
    </li>
  );
}

/** The open runs, and the tile that adds more. */
function RunList() {
  const report = useReport();
  return (
    <section aria-labelledby="sidebar-runs">
      <h2 class={sidebarHeading} id="sidebar-runs">
        {report.model.runs.length === 1 ? 'Run' : 'Runs'}
      </h2>
      <ul class={['m-0 grid list-none gap-2 p-0', narrow.runList]}>
        <For each={runIndices(report.model)}>{(run) => <RunCard run={run} />}</For>
        <li>
          <OpenArchivesButton class="grid w-full cursor-pointer gap-0.5 rounded-[10px] border border-dashed border-axis bg-transparent px-3 py-2.5 text-left text-ink-1 hover:border-focus hover:bg-wash">
            <span class="flex items-center gap-1.5 font-semibold">
              <Plus size={iconSize} aria-hidden="true" />
              Add runs
            </span>
            <span class="text-[0.88em] text-ink-2">Open .diskbench.zip files, or drop them on the page</span>
          </OpenArchivesButton>
        </li>
      </ul>
    </section>
  );
}

const field = ['mb-3', narrow.field].join(' ');

// The option that names runs by their names. Attribute ids hold a colon, so this one is unique.
const byName: Option = { id: 'name', title: 'Name' };

/**
 * Chooses what the page calls its runs: their names, or an attribute in
 * which they differ, such as the I/O engine. The select is absent while
 * the runs differ in nothing.
 */
function NameBySelect() {
  const report = useReport();
  const options = (): Option[] => [byName, ...report.model.nameOptions];
  const chosen = () => options().find((option) => option.id === report.model.nameBy) ?? byName;
  return (
    <Show when={report.isComparison && report.model.nameOptions.length > 0}>
      <Choice
        label="Name runs by"
        class={field}
        options={options()}
        value={chosen()}
        onChange={(option) => report.workspace.chooseNameBy(option === byName ? null : option.id)}
      />
    </Show>
  );
}

/** A percentile and where it is in the list of percentiles of the report. */
interface PercentileOption extends Option {
  readonly index: number;
}

function PercentileSelect() {
  const report = useReport();
  const options = (): PercentileOption[] =>
    report.model.percentiles.map((percentile, index) => ({
      id: String(index),
      title: format.percentile(percentile),
      index,
    }));
  return (
    <Show when={options()[report.percentileIndex()]}>
      {(chosen) => (
        <Choice
          label="Latency percentile"
          class={field}
          options={options()}
          value={chosen()}
          onChange={(option) => report.selectPercentile(option.index)}
        />
      )}
    </Show>
  );
}

/** The settings that apply to every chart and table of the page. */
function ViewSettings() {
  return (
    <section aria-labelledby="sidebar-view">
      <h2 class={sidebarHeading} id="sidebar-view">
        View
      </h2>
      <div class={narrow.viewFields}>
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
    <nav aria-labelledby="sidebar-sections">
      <h2 class={sidebarHeading} id="sidebar-sections">
        Sections
      </h2>
      <ul class={['m-0 list-none p-0', narrow.sectionList]}>
        <For each={props.sections}>
          {(section, index) => (
            <li>
              <button
                type="button"
                class={[
                  'block w-full cursor-pointer border-y-0 border-r-0 border-l-2 border-l-solid border-l-grid bg-transparent px-2.5 py-0.75 text-left text-ink-2 hover:text-ink-1',
                  'aria-[current=location]:border-l-focus aria-[current=location]:font-semibold aria-[current=location]:text-ink-1',
                  narrow.sectionLink,
                ]}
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

const stripButton =
  'grid size-7 cursor-pointer place-items-center rounded-md border border-edge bg-surface p-0 text-ink-2';

/** The collapsed sidebar: one colour per run, which shows or hides it, and the button that adds runs. */
function SidebarStrip() {
  const report = useReport();
  const picker = createArchivePicker();
  return (
    <div class="grid justify-items-center gap-2 max-[900px]:hidden">
      <For each={runIndices(report.model)}>
        {(run) => (
          <HintedButton
            label={`Show or hide ${report.model.runs[run]?.label ?? 'the run'}`}
            side="right"
            class={[stripButton, 'border-solid disabled:cursor-default']}
            aria-pressed={report.isVisible(run) ? 'true' : 'false'}
            disabled={!report.isComparison}
            onClick={(event) => report.toggleRun(run, event.altKey)}
            onMouseEnter={() => report.focus(run)}
            onMouseLeave={() => report.focus(null)}
          >
            <Swatch run={run} hollow={!report.isVisible(run)} />
          </HintedButton>
        )}
      </For>
      <HintedButton
        label="Add runs"
        side="right"
        class={[stripButton, 'border-dashed hover:bg-wash']}
        onClick={picker.choose}
      >
        <Plus size={iconSize} aria-hidden="true" />
      </HintedButton>
      {picker.input}
    </div>
  );
}

export function Sidebar(props: { readonly sections: readonly Section[] }) {
  const report = useReport();
  const collapsed = () => report.workspace.sidebarCollapsed();
  return (
    <aside
      // An island that stays below the app bar and reaches down to the gap above the bottom of the window.
      class={[
        'island sticky top-[var(--bar-height)] grid h-[calc(100vh-var(--bar-height)-var(--island-gap))] content-start gap-3 overflow-y-auto pt-3 pb-4',
        // Collapsed, the strip of run colours fills the narrow island.
        collapsed() ? 'px-2' : 'px-3',
        'max-[900px]:static max-[900px]:h-auto max-[900px]:overflow-visible print:hidden',
      ]}
      aria-label="Runs and view settings"
    >
      <HintedButton
        label={collapsed() ? 'Expand the sidebar' : 'Collapse the sidebar'}
        side={collapsed() ? 'right' : 'bottom'}
        // Open, the button sits on the line of the first heading; collapsed, above the run colours.
        class={[iconButton, 'max-[900px]:hidden', collapsed() ? 'justify-self-center' : 'absolute top-1.5 right-2']}
        aria-expanded={collapsed() ? 'false' : 'true'}
        aria-controls="sidebar-content"
        onClick={() => report.workspace.collapseSidebar(!collapsed())}
      >
        <Show when={collapsed()} fallback={<PanelLeftClose size={iconSize} aria-hidden="true" />}>
          <PanelLeftOpen size={iconSize} aria-hidden="true" />
        </Show>
      </HintedButton>
      <div class={['gap-6', collapsed() ? 'hidden max-[900px]:grid' : 'grid']} id="sidebar-content">
        <RunList />
        <Show when={report.model.runs.length > 0}>
          <ViewSettings />
          <SectionList sections={props.sections} />
        </Show>
      </div>
      <Show when={collapsed()}>
        <SidebarStrip />
      </Show>
    </aside>
  );
}
