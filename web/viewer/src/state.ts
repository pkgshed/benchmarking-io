// The state of the page. The workspace holds what survives adding and
// removing runs: the loaded runs, which are hidden, the percentile, the
// theme. Each merged view of the runs gets a report state on top, which
// the charts and tables read by run position.
import { type Accessor, createContext, createMemo, createSignal, onSettled, useContext } from 'solid-js';
import type { ChartInputs } from './charts/parts';
import { type RunIndex, runIndices } from './model/access';
import { type Anchors, anchorsOf } from './model/anchors';
import { MaxRuns, type RunReport } from './model/generated';
import { type Reading, readingsOf } from './model/readings';
import { defaultPercentiles, type LoadedRun, type Model, mergeRuns } from './model/view';
import { applyTheme, type Chrome, readChrome, type ThemeChoice } from './theme';

/** A file the page could not open, and why. */
export interface LoadError {
  readonly source: string;
  readonly reason: string;
}

/** A run document and where it came from. */
export interface RunSource {
  readonly report: RunReport;
  readonly source: string;
}

export interface Workspace {
  readonly loaded: Accessor<readonly LoadedRun[]>;
  /** The loaded runs merged and compared; a new model on every change. */
  readonly view: Accessor<Model>;
  readonly loadErrors: Accessor<readonly LoadError[]>;
  readonly hiddenKeys: Accessor<ReadonlySet<string>>;
  readonly focusedKey: Accessor<string | null>;
  readonly percentileIndex: Accessor<number>;
  readonly themeChoice: Accessor<ThemeChoice>;
  readonly chrome: Accessor<Chrome>;
  /** Whether the sidebar of the viewer is collapsed to a strip of run colours. */
  readonly sidebarCollapsed: Accessor<boolean>;
  /** Adds runs up to the palette's eight colours; the rest become errors. */
  readonly addRuns: (sources: readonly RunSource[], errors: readonly LoadError[]) => void;
  readonly dismissErrors: () => void;
  readonly removeRun: (key: string) => void;
  readonly setBaseline: (key: string) => void;
  /** Names the runs by an attribute, or by their names when id is null. */
  readonly chooseNameBy: (id: string | null) => void;
  /** Shows or hides a run everywhere; solo shows only this run. */
  readonly toggleRun: (key: string, solo: boolean) => void;
  /** Highlights a run in every chart and table on screen. */
  readonly focus: (key: string | null) => void;
  readonly selectPercentile: (index: number) => void;
  readonly chooseTheme: (choice: ThemeChoice) => void;
  readonly collapseSidebar: (collapsed: boolean) => void;
}

const darkSchemeQuery = '(prefers-color-scheme: dark)';

const sameRun = (a: RunReport, b: RunReport): boolean =>
  a.run.name === b.run.name && a.run.startedAt === b.run.startedAt;

/**
 * Admits new runs while colour slots last, each into the first free
 * slot, so a run keeps its colour when others are removed.
 */
function admit(loaded: readonly LoadedRun[], sources: readonly RunSource[], nextKey: () => string) {
  const admitted = [...loaded];
  const errors: LoadError[] = [];
  for (const { report, source } of sources) {
    if (admitted.some((run) => sameRun(run.report, report))) {
      errors.push({ source, reason: `the run ${report.run.name} is already open` });
      continue;
    }
    const used = new Set(admitted.map((run) => run.slot));
    const slot = Array.from({ length: MaxRuns }, (_, index) => index).find((candidate) => !used.has(candidate));
    if (slot === undefined) {
      errors.push({ source, reason: `at most ${MaxRuns} runs can be compared, one per colour` });
      continue;
    }
    admitted.push({ key: nextKey(), slot, source, report });
  }
  return { admitted, errors };
}

/** Creates the workspace; call it from a component body. The first run is the baseline. */
export function createWorkspace(initial: readonly RunSource[]): Workspace {
  let counter = 0;
  const nextKey = () => `run-${counter++}`;
  const start = admit([], initial, nextKey);

  const [loaded, setLoaded] = createSignal<readonly LoadedRun[]>(start.admitted);
  const [loadErrors, setLoadErrors] = createSignal<readonly LoadError[]>(start.errors);
  const [baselineKey, setBaselineKey] = createSignal<string | null>(start.admitted[0]?.key ?? null);
  const [hiddenKeys, setHiddenKeys] = createSignal<ReadonlySet<string>>(new Set());
  const [focusedKey, setFocusedKey] = createSignal<string | null>(null);
  const [themeChoice, setThemeChoice] = createSignal<ThemeChoice>('auto');
  const [sidebarCollapsed, setSidebarCollapsed] = createSignal(false);
  const [systemDark, setSystemDark] = createSignal(window.matchMedia(darkSchemeQuery).matches);

  onSettled(() => {
    const query = window.matchMedia(darkSchemeQuery);
    const listener = () => setSystemDark(query.matches);
    query.addEventListener('change', listener);
    return () => query.removeEventListener('change', listener);
  });

  const [nameBy, setNameBy] = createSignal<string | null>(null);
  const view = createMemo(() => mergeRuns(loaded(), { baselineKey: baselineKey(), nameBy: nameBy() }));
  const percentiles = start.admitted[0]?.report.percentiles ?? defaultPercentiles;
  const [percentileIndex, setPercentileIndex] = createSignal(Math.max(0, percentiles.indexOf(99)));

  // The colours come from the style sheet, so they are read again
  // whenever the theme or the system colour scheme changes.
  const chrome = createMemo(() => {
    themeChoice();
    systemDark();
    return readChrome();
  });

  const allKeys = () => loaded().map((run) => run.key);

  return {
    loaded,
    view,
    loadErrors,
    hiddenKeys,
    focusedKey,
    percentileIndex,
    themeChoice,
    chrome,
    sidebarCollapsed,
    addRuns: (sources, errors) => {
      const result = admit(loaded(), sources, nextKey);
      setLoaded(result.admitted);
      setLoadErrors([...errors, ...result.errors]);
      if (baselineKey() === null) {
        setBaselineKey(result.admitted[0]?.key ?? null);
      }
    },
    dismissErrors: () => setLoadErrors([]),
    removeRun: (key) => {
      const remaining = loaded().filter((run) => run.key !== key);
      setLoaded(remaining);
      setHiddenKeys((current) => new Set([...current].filter((hidden) => hidden !== key)));
      if (baselineKey() === key) {
        setBaselineKey(remaining[0]?.key ?? null);
      }
    },
    setBaseline: setBaselineKey,
    chooseNameBy: setNameBy,
    toggleRun: (key, solo) =>
      setHiddenKeys((current) => {
        if (solo) {
          return new Set(allKeys().filter((other) => other !== key));
        }
        if (current.has(key)) {
          return new Set([...current].filter((other) => other !== key));
        }
        const lastVisible = allKeys().length - current.size <= 1;
        return lastVisible ? current : new Set([...current, key]);
      }),
    focus: setFocusedKey,
    selectPercentile: setPercentileIndex,
    chooseTheme: (choice) => {
      // The attribute changes first, so the colours read next are the new ones.
      applyTheme(choice);
      setThemeChoice(choice);
    },
    collapseSidebar: setSidebarCollapsed,
  };
}

/** The state of one merged view, addressed by run position. */
export interface ReportState {
  readonly workspace: Workspace;
  readonly model: Model;
  readonly isComparison: boolean;
  readonly baseline: RunIndex;
  readonly visibleRuns: Accessor<readonly RunIndex[]>;
  readonly isVisible: (run: RunIndex) => boolean;
  readonly percentileIndex: Accessor<number>;
  readonly percentile: Accessor<number>;
  readonly focusedRun: Accessor<RunIndex | null>;
  readonly themeChoice: Accessor<ThemeChoice>;
  readonly chartInputs: Accessor<ChartInputs>;
  /** What the numbers of the runs likely mean, in plain words. */
  readonly readings: readonly Reading[];
  /** The anchors of the categories and test cards, for links to them. */
  readonly anchors: Anchors;
  readonly toggleRun: (run: RunIndex, solo: boolean) => void;
  readonly focus: (run: RunIndex | null) => void;
  readonly selectPercentile: (index: number) => void;
  readonly chooseTheme: (choice: ThemeChoice) => void;
}

/**
 * The workspace of the page. The root layout creates it once and keeps
 * it while its reader moves between pages, so open runs stay open.
 */
export const WorkspaceContext = createContext<Workspace>();

export const useWorkspace = (): Workspace => useContext(WorkspaceContext);

export const ReportContext = createContext<ReportState>();

export const useReport = (): ReportState => useContext(ReportContext);

/** Creates the state of one view; call it from a component body. */
export function createReportState(workspace: Workspace, model: Model): ReportState {
  const keyOf = (run: RunIndex): string => model.runs[run]?.key ?? '';
  const isVisible = (run: RunIndex) => !workspace.hiddenKeys().has(keyOf(run));
  const visibleRuns = createMemo(() => runIndices(model).filter(isVisible));
  const percentile = createMemo(() => model.percentiles[workspace.percentileIndex()] ?? 99);
  const focusedRun = createMemo(() => {
    const index = model.runs.findIndex((run) => run.key === workspace.focusedKey());
    return index === -1 ? null : (index as RunIndex);
  });
  const chartInputs = createMemo(
    (): ChartInputs => ({
      chrome: workspace.chrome(),
      runs: model.runs,
      visibleRuns: visibleRuns(),
      percentileIndex: workspace.percentileIndex(),
      percentile: percentile(),
    }),
  );

  return {
    workspace,
    model,
    isComparison: model.runs.length > 1,
    baseline: model.comparison.baseline as RunIndex,
    visibleRuns,
    isVisible,
    percentileIndex: workspace.percentileIndex,
    percentile,
    focusedRun,
    themeChoice: workspace.themeChoice,
    chartInputs,
    readings: readingsOf(model),
    anchors: anchorsOf(model.categories, model.tests),
    toggleRun: (run, solo) => workspace.toggleRun(keyOf(run), solo),
    focus: (run) => workspace.focus(run === null ? null : keyOf(run)),
    selectPercentile: workspace.selectPercentile,
    chooseTheme: workspace.chooseTheme,
  };
}
