// One chart. Its ECharts instance is created when it scrolls near the
// viewport, so a long report opens fast, and it redraws whenever a
// signal its option reads changes.
import type { ECElementEvent } from 'echarts';
import { createEffect, createSignal, onSettled, Show } from 'solid-js';
import { useReport } from '../state';
import { type ChartOption, connect, type ECharts, init } from './echarts';
import { runOfSeriesId, runSeriesId } from './parts';

interface ChartProps {
  readonly caption: string;
  /** Secondary text after the caption. */
  readonly note?: string | undefined;
  readonly height?: number | undefined;
  /** Charts of one group share their pointer, tooltip and zoom. */
  readonly group?: string | undefined;
  /** Read once the chart is near the viewport, and again on every change of what it reads. */
  readonly option: ChartOption;
  readonly onPointClick?: ((params: ECElementEvent) => void) | undefined;
}

export function Chart(props: ChartProps) {
  const report = useReport();
  const [near, setNear] = createSignal(false);
  const [onScreen, setOnScreen] = createSignal(false);
  let container: HTMLDivElement | undefined;
  let chart: ECharts | undefined;

  const createChart = (element: HTMLDivElement): ECharts => {
    const instance = init(element, undefined, { renderer: 'svg' });
    if (props.group) {
      instance.group = props.group;
      connect(props.group);
    }
    instance.on('mouseover', (params) => {
      const run = runOfSeriesId((params as ECElementEvent).seriesId);
      if (run !== null) {
        report.focus(run);
      }
    });
    instance.on('mouseout', () => report.focus(null));
    instance.on('click', (params) => props.onPointClick?.(params as ECElementEvent));
    return instance;
  };

  onSettled(() => {
    if (!container) {
      return;
    }
    const visibility = new IntersectionObserver(
      ([entry]) => {
        setOnScreen(entry?.isIntersecting ?? false);
        if (entry?.isIntersecting) {
          setNear(true);
        }
      },
      { rootMargin: '400px 0px' },
    );
    const size = new ResizeObserver(() => chart?.resize());
    visibility.observe(container);
    size.observe(container);
    return () => {
      visibility.disconnect();
      size.disconnect();
      chart?.dispose();
    };
  });

  createEffect(
    () => (near() ? props.option : undefined),
    (option) => {
      if (!option || !container) {
        return;
      }
      chart ??= createChart(container);
      chart.setOption(option, { notMerge: true });
    },
  );

  // Highlighting runs only in charts on screen keeps hovering cheap.
  createEffect(
    () => (onScreen() ? report.focusedRun() : undefined),
    (focused) => {
      if (!chart || focused === undefined) {
        return;
      }
      chart.dispatchAction({ type: 'downplay' });
      if (focused !== null) {
        chart.dispatchAction({ type: 'highlight', seriesId: runSeriesId(focused) });
      }
    },
  );

  return (
    <figure class="m-0 min-w-0">
      <figcaption class="text-[0.92rem] font-semibold">
        {props.caption}
        <Show when={props.note}>{(note) => <span class="caption-note"> · {note()}</span>}</Show>
      </figcaption>
      <div
        ref={(element) => {
          container = element;
        }}
        class="mt-1.5 h-[260px] w-full"
        style={props.height ? { height: `${props.height}px` } : undefined}
        role="img"
        aria-label={`${props.caption}. The data table lists the same values.`}
      />
    </figure>
  );
}
