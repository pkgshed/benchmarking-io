// The pieces every chart is built from: thin marks, a hairline grid,
// recessive axes, and tooltips that lead with the value.
import type {
  DataZoomComponentOption,
  DefaultLabelFormatterCallbackParams,
  TooltipComponentFormatterCallbackParams,
  TooltipComponentOption,
  XAXisComponentOption,
  YAXisComponentOption,
} from 'echarts';
import * as format from '../format';
import type { RunIndex } from '../model/access';
import type { Float } from '../model/generated';
import type { ViewRun } from '../model/view';
import type { Chrome } from '../theme';
import type { ChartOption, LineSeriesOption, ScatterSeriesOption } from './echarts';
import { tooltipBox } from './tooltip';

/** What every chart builder reads besides its data. */
export interface ChartInputs {
  readonly chrome: Chrome;
  readonly runs: readonly ViewRun[];
  readonly visibleRuns: readonly RunIndex[];
  readonly percentileIndex: number;
  /** The selected latency percentile, for example 99. */
  readonly percentile: number;
}

type AxisOption = XAXisComponentOption & YAXisComponentOption;
type CallbackParams = DefaultLabelFormatterCallbackParams;

export const runSeriesId = (run: RunIndex): string => `run-${run}`;

/** Recovers the run from a series id, or null for other series. */
export function runOfSeriesId(seriesId: string | undefined): RunIndex | null {
  const match = /^run-(\d+)$/.exec(seriesId ?? '');
  return match ? (Number(match[1]) as RunIndex) : null;
}

/** A run's colour comes from its slot, so it never changes while the run stays loaded. */
export const runColour = (inputs: ChartInputs, run: RunIndex): string =>
  inputs.chrome.series[(inputs.runs[run]?.slot ?? run) % inputs.chrome.series.length] ?? inputs.chrome.ink1;

export const runLabel = (inputs: ChartInputs, run: RunIndex): string => inputs.runs[run]?.label ?? `run ${run + 1}`;

export const baseOption = (inputs: ChartInputs): ChartOption => ({
  animation: false,
  textStyle: { fontFamily: inputs.chrome.font, color: inputs.chrome.ink2 },
  grid: { left: 8, right: 24, top: 16, bottom: 8 },
});

/** A grid with room for an x-axis name below the labels. */
export const namedAxisGrid = { left: 8, right: 24, top: 16, bottom: 30 };

/** A grid with room for a zoom slider below the x-axis labels. */
export const zoomGrid = { left: 8, right: 24, top: 16, bottom: 44 };

export interface ValueAxisSettings {
  readonly name?: string;
  readonly formatter?: (value: number) => string;
  readonly log?: boolean;
  readonly logBase?: number;
  readonly min?: number | 'dataMin';
  readonly max?: number | ((extent: { min: number; max: number }) => number);
  readonly scale?: boolean;
}

export const valueAxis = (inputs: ChartInputs, settings: ValueAxisSettings = {}): AxisOption =>
  ({
    type: settings.log ? 'log' : 'value',
    logBase: settings.log ? (settings.logBase ?? 10) : undefined,
    name: settings.name,
    nameLocation: 'middle',
    nameGap: 26,
    nameTextStyle: { color: inputs.chrome.ink2 },
    min: settings.min,
    max: settings.max,
    scale: settings.scale,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: inputs.chrome.ink2, formatter: settings.formatter, hideOverlap: true },
    splitLine: { lineStyle: { color: inputs.chrome.grid, width: 1 } },
  }) as AxisOption;

export const categoryAxis = (
  inputs: ChartInputs,
  settings: { readonly data: readonly string[]; readonly name?: string; readonly inverse?: boolean },
): AxisOption =>
  ({
    type: 'category',
    data: [...settings.data],
    name: settings.name,
    inverse: settings.inverse,
    nameLocation: 'middle',
    nameGap: 26,
    nameTextStyle: { color: inputs.chrome.ink2 },
    axisLine: { lineStyle: { color: inputs.chrome.axis } },
    axisTick: { show: false },
    axisLabel: { color: inputs.chrome.ink2, hideOverlap: true },
  }) as AxisOption;

/**
 * Latency spans decades between QD1 and QD64, or p50 and p99.99, so it
 * gets a log axis. Within one decade, a linear axis from zero reads
 * better and shows more ticks.
 */
export function latencyAxis(inputs: ChartInputs, values: readonly (Float | undefined)[]): AxisOption {
  const finite = values.filter(format.isNumber).filter((value) => value > 0);
  const spread = finite.length > 0 ? Math.max(...finite) / Math.min(...finite) : 1;
  return spread >= 20
    ? valueAxis(inputs, { log: true, formatter: format.latency })
    : valueAxis(inputs, { min: 0, formatter: format.latency });
}

const tooltipFrame = (inputs: ChartInputs): TooltipComponentOption => ({
  backgroundColor: inputs.chrome.surface,
  borderColor: inputs.chrome.grid,
  borderWidth: 1,
  padding: [8, 10],
  textStyle: { color: inputs.chrome.ink1, fontFamily: inputs.chrome.font, fontSize: 12 },
  extraCssText: 'box-shadow: 0 2px 8px rgba(0,0,0,0.12);',
});

const asList = (params: TooltipComponentFormatterCallbackParams): CallbackParams[] =>
  Array.isArray(params) ? params : [params];

/** Reads coordinate i of a point given as [x, y] or { value: [x, y] }. */
export function coordinate(params: CallbackParams, index: number): number | undefined {
  const value = params.value;
  if (Array.isArray(value)) {
    const item = value[index];
    return typeof item === 'number' ? item : undefined;
  }
  return typeof value === 'number' ? value : undefined;
}

/** One tooltip for every run at the pointer's x position. */
export const axisTooltip = (
  inputs: ChartInputs,
  titleOf: (first: CallbackParams) => string,
  valueText: (params: CallbackParams) => string,
): TooltipComponentOption => ({
  ...tooltipFrame(inputs),
  trigger: 'axis',
  axisPointer: { type: 'line', lineStyle: { color: inputs.chrome.axis, width: 1 } },
  formatter: (params) => {
    const list = asList(params);
    const first = list[0];
    if (!first) {
      return '';
    }
    const rows = list
      .filter((item) => runOfSeriesId(item.seriesId) !== null)
      .map((item) => ({ colour: String(item.color ?? ''), value: valueText(item), label: item.seriesName ?? '' }));
    return tooltipBox(titleOf(first), rows);
  },
});

/** A tooltip for the mark under the pointer. */
export const itemTooltip = (
  inputs: ChartInputs,
  describe: (params: CallbackParams) => {
    readonly title: string;
    readonly value: string;
    /** The colour of the key, for an item whose fill is not its colour, such as a hollow dot. */
    readonly colour?: string;
  },
): TooltipComponentOption => ({
  ...tooltipFrame(inputs),
  trigger: 'item',
  formatter: (params) => {
    const [item] = asList(params);
    if (!item) {
      return '';
    }
    const { title, value, colour } = describe(item);
    return tooltipBox(title, [{ colour: colour ?? String(item.color ?? ''), value, label: item.seriesName ?? '' }]);
  },
});

type LineData = LineSeriesOption['data'];

const plottedValue = (item: unknown): unknown => {
  const value = item && typeof item === 'object' && 'value' in item ? item.value : item;
  return Array.isArray(value) ? value[1] : value;
};

/** A 2 px line in the run's colour. Short series show their points. */
export function lineSeries(inputs: ChartInputs, run: RunIndex, data: LineData, extra: LineSeriesOption = {}) {
  const colour = runColour(inputs, run);
  const points = (data ?? []).filter((item) => typeof plottedValue(item) === 'number').length;
  return {
    id: runSeriesId(run),
    name: runLabel(inputs, run),
    type: 'line',
    data,
    symbol: 'circle',
    symbolSize: 8,
    showSymbol: points <= 24,
    connectNulls: false,
    lineStyle: { width: 2, color: colour, cap: 'round', join: 'round' },
    itemStyle: { color: colour, borderColor: inputs.chrome.surface, borderWidth: 2 },
    emphasis: { focus: 'series', blurScope: 'coordinateSystem', lineStyle: { width: 2 } },
    blur: { lineStyle: { opacity: 0.2 }, itemStyle: { opacity: 0.2 } },
    ...extra,
  } satisfies LineSeriesOption;
}

const showsEndLabels = (inputs: ChartInputs): boolean =>
  inputs.visibleRuns.length >= 2 && inputs.visibleRuns.length <= 4;

/**
 * Widens a grid's right margin for end labels. ECharts keeps axis labels
 * inside the chart, but not series labels, so the room is estimated from
 * the longest run label.
 */
export function withEndLabelRoom<T extends { readonly right: number }>(inputs: ChartInputs, grid: T): T {
  if (!showsEndLabels(inputs)) {
    return grid;
  }
  const longest = Math.max(...inputs.visibleRuns.map((run) => runLabel(inputs, run).length));
  const averageCharacterWidth = 7;
  return { ...grid, right: Math.min(180, grid.right + longest * averageCharacterWidth) };
}

/**
 * Names lines at their ends when there are two to four runs. Labels that
 * would overlap are hidden; the run chips and tooltips name them too.
 * Pair it with withEndLabelRoom for the grid.
 */
export function endLabel(inputs: ChartInputs, run: RunIndex): LineSeriesOption {
  if (!showsEndLabels(inputs)) {
    return {};
  }
  return {
    endLabel: { show: true, formatter: runLabel(inputs, run), color: inputs.chrome.ink2, distance: 6 },
    labelLayout: { hideOverlap: true },
  };
}

/** An 11 px dot with a surface ring, for dot plots. */
export function dotSeries(
  inputs: ChartInputs,
  run: RunIndex,
  data: ScatterSeriesOption['data'],
  extra: ScatterSeriesOption = {},
) {
  return {
    id: runSeriesId(run),
    name: runLabel(inputs, run),
    type: 'scatter',
    data,
    symbolSize: 11,
    itemStyle: { color: runColour(inputs, run), borderColor: inputs.chrome.surface, borderWidth: 2 },
    emphasis: { focus: 'series', blurScope: 'coordinateSystem', scale: 1.3 },
    blur: { itemStyle: { opacity: 0.2 } },
    cursor: 'pointer',
    ...extra,
  } satisfies ScatterSeriesOption;
}

/** A vertical reference line, for example at the baseline or a percentile. */
export const verticalMarker = (inputs: ChartInputs, x: number, label: string, position: 'start' | 'end' = 'end') => ({
  symbol: 'none',
  silent: true,
  lineStyle: { color: inputs.chrome.axis, width: 1, type: 'solid' as const },
  label: { formatter: label, color: inputs.chrome.ink2, position },
  data: [{ xAxis: x }],
});

/**
 * Zoom controls for timelines: a thin slider, and Shift + scroll, so the
 * mouse wheel still scrolls the page.
 */
export const zoomControls = (inputs: ChartInputs): DataZoomComponentOption[] => [
  {
    type: 'inside',
    xAxisIndex: 0,
    filterMode: 'none',
    zoomOnMouseWheel: 'shift',
    moveOnMouseMove: false,
    moveOnMouseWheel: false,
  },
  {
    type: 'slider',
    xAxisIndex: 0,
    filterMode: 'none',
    height: 14,
    bottom: 2,
    showDetail: false,
    borderColor: inputs.chrome.grid,
    fillerColor: 'rgba(128,128,128,0.12)',
    backgroundColor: 'transparent',
    dataBackground: {
      lineStyle: { color: inputs.chrome.axis, width: 1 },
      areaStyle: { color: inputs.chrome.grid },
    },
    handleStyle: { color: inputs.chrome.surface, borderColor: inputs.chrome.axis },
    moveHandleSize: 0,
  },
];
