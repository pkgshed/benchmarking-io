// The state every chart and table shares: which runs are shown, which
// latency percentile is selected, which run is hovered, and the theme.
import { type Accessor, createContext, createMemo, createSignal, onSettled, useContext } from 'solid-js';
import type { ChartInputs } from './charts/parts';
import { type RunIndex, runIndices } from './model/access';
import type { Model } from './model/generated';
import { applyTheme, readChrome, type ThemeChoice } from './theme';

export interface ReportState {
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
  /** Shows or hides a run everywhere; solo shows only this run. */
  readonly toggleRun: (run: RunIndex, solo: boolean) => void;
  readonly selectPercentile: (index: number) => void;
  /** Highlights a run in every chart and table on screen. */
  readonly focus: (run: RunIndex | null) => void;
  readonly chooseTheme: (choice: ThemeChoice) => void;
}

export const ReportContext = createContext<ReportState>();

export const useReport = (): ReportState => useContext(ReportContext);

const darkSchemeQuery = '(prefers-color-scheme: dark)';

/** Creates the state of one report; call it from a component body. */
export function createReportState(model: Model): ReportState {
  const allRuns = runIndices(model);
  const [hidden, setHidden] = createSignal<ReadonlySet<RunIndex>>(new Set());
  const [percentileIndex, setPercentileIndex] = createSignal(Math.max(0, model.percentiles.indexOf(99)));
  const [focusedRun, setFocusedRun] = createSignal<RunIndex | null>(null);
  const [themeChoice, setThemeChoice] = createSignal<ThemeChoice>('auto');
  const [systemDark, setSystemDark] = createSignal(window.matchMedia(darkSchemeQuery).matches);

  onSettled(() => {
    const query = window.matchMedia(darkSchemeQuery);
    const listener = () => setSystemDark(query.matches);
    query.addEventListener('change', listener);
    return () => query.removeEventListener('change', listener);
  });

  const visibleRuns = createMemo(() => allRuns.filter((run) => !hidden().has(run)));
  const percentile = createMemo(() => model.percentiles[percentileIndex()] ?? 99);

  // The colours come from the style sheet, so they are read again
  // whenever the theme or the system colour scheme changes.
  const chrome = createMemo(() => {
    themeChoice();
    systemDark();
    return readChrome();
  });

  const chartInputs = createMemo(
    (): ChartInputs => ({
      chrome: chrome(),
      runs: model.runs,
      visibleRuns: visibleRuns(),
      percentileIndex: percentileIndex(),
      percentile: percentile(),
    }),
  );

  const toggleRun = (run: RunIndex, solo: boolean) =>
    setHidden((current) => {
      if (solo) {
        return new Set(allRuns.filter((other) => other !== run));
      }
      if (current.has(run)) {
        return new Set([...current].filter((other) => other !== run));
      }
      const lastVisible = allRuns.length - current.size <= 1;
      return lastVisible ? current : new Set([...current, run]);
    });

  return {
    model,
    isComparison: model.runs.length > 1,
    baseline: model.comparison.baseline as RunIndex,
    visibleRuns,
    isVisible: (run) => !hidden().has(run),
    percentileIndex,
    percentile,
    focusedRun,
    themeChoice,
    chartInputs,
    toggleRun,
    selectPercentile: setPercentileIndex,
    focus: setFocusedRun,
    chooseTheme: (choice) => {
      // The attribute changes first, so the colours read next are the new ones.
      applyTheme(choice);
      setThemeChoice(choice);
    },
  };
}
