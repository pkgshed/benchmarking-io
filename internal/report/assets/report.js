// diskbench report page.
//
// All charts on the page behave as one coordinated visualization:
//
//  - The run chips at the top are the shared legend and filter. Hiding a
//    run removes it from every chart and table; colours stay with runs.
//  - The latency percentile selector drives every latency chart, every
//    latency column and the marker in the distribution charts.
//  - Hovering a run in any chart, chip or table row highlights that run
//    everywhere on screen.
//  - Within a test card, charts that share an axis share their pointer,
//    tooltip and zoom (echarts.connect).
//  - Clicking a point in the overview jumps to the test it summarizes.
//
// Text that comes from the data (run labels, test titles) is inserted
// with textContent, never as HTML.
'use strict';

(() => {
  const model = JSON.parse(document.getElementById('report-data').textContent);
  const runCount = model.runs.length;
  const isComparison = runCount > 1;

  // ---------------------------------------------------------------
  // State shared by every chart and table.
  // ---------------------------------------------------------------

  const state = {
    hidden: new Set(),
    percentileIndex: Math.max(0, model.percentiles.indexOf(99)),
    focusedRun: null,
  };

  const visibleRuns = () => model.runs.map((_, index) => index).filter((index) => !state.hidden.has(index));
  const selectedPercentile = () => model.percentiles[state.percentileIndex];
  const runSeriesId = (runIndex) => `run-${runIndex}`;
  const runOfSeriesId = (seriesId) => {
    const match = /^run-(\d+)/.exec(seriesId || '');
    return match ? Number(match[1]) : null;
  };

  // ---------------------------------------------------------------
  // Number formatting. Decimal units for throughput, as drive
  // specifications use them; binary units for sizes.
  // ---------------------------------------------------------------

  const trim = (value, decimals) => String(Number(value.toFixed(decimals)));
  const threeDigits = (value) => {
    const magnitude = Math.abs(value);
    return trim(value, magnitude >= 100 ? 0 : magnitude >= 10 ? 1 : 2);
  };
  const isNumber = (value) => typeof value === 'number' && Number.isFinite(value);
  const missing = '–';

  const format = {
    bandwidth(bytesPerSecond) {
      if (!isNumber(bytesPerSecond)) return missing;
      if (bytesPerSecond === 0) return '0';
      const megabytes = bytesPerSecond / 1e6;
      if (megabytes >= 1000) return `${trim(megabytes / 1000, 2)} GB/s`;
      if (megabytes >= 1) return `${threeDigits(megabytes)} MB/s`;
      return `${threeDigits(bytesPerSecond / 1e3)} kB/s`;
    },
    count(value) {
      if (!isNumber(value)) return missing;
      if (value >= 1e6) return `${trim(value / 1e6, 2)}M`;
      if (value >= 1e3) return `${trim(value / 1e3, 1)}k`;
      return threeDigits(value);
    },
    iops(value) {
      return isNumber(value) ? `${format.count(value)} IOPS` : missing;
    },
    latency(nanoseconds) {
      if (!isNumber(nanoseconds)) return missing;
      if (nanoseconds === 0) return '0';
      if (nanoseconds >= 1e9) return `${threeDigits(nanoseconds / 1e9)} s`;
      if (nanoseconds >= 1e6) return `${threeDigits(nanoseconds / 1e6)} ms`;
      if (nanoseconds >= 1e3) return `${threeDigits(nanoseconds / 1e3)} µs`;
      return `${Math.round(nanoseconds)} ns`;
    },
    bytes(value) {
      if (!isNumber(value)) return missing;
      const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
      let scaled = value;
      let unit = 0;
      while (scaled >= 1024 && unit < units.length - 1) {
        scaled /= 1024;
        unit += 1;
      }
      return `${trim(scaled, 2)} ${units[unit]}`;
    },
    decimalBytes(value) {
      if (!isNumber(value)) return missing;
      if (value >= 1e12) return `${threeDigits(value / 1e12)} TB`;
      if (value >= 1e9) return `${threeDigits(value / 1e9)} GB`;
      return `${threeDigits(value / 1e6)} MB`;
    },
    duration(seconds) {
      if (!isNumber(seconds)) return missing;
      const whole = Math.round(seconds);
      const hours = Math.floor(whole / 3600);
      const minutes = Math.floor((whole % 3600) / 60);
      const rest = whole % 60;
      if (hours > 0) return `${hours}h${String(minutes).padStart(2, '0')}m`;
      if (minutes > 0) return `${minutes}m${String(rest).padStart(2, '0')}s`;
      return `${rest}s`;
    },
    // Minutes and seconds, for timelines of two minutes or more.
    clock(seconds) {
      if (!isNumber(seconds)) return missing;
      const whole = Math.round(seconds);
      return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, '0')}`;
    },
    seconds(seconds) {
      return isNumber(seconds) ? `${trim(seconds, 1)} s` : missing;
    },
    percent(ratio) {
      return isNumber(ratio) ? `${trim(ratio * 100, ratio >= 10 ? 0 : 1)}%` : missing;
    },
    percentile(percent) {
      return `p${trim(percent, 4)}`;
    },
    blockSize(text) {
      const match = /^(\d+)([kmg]?)$/i.exec(text || '');
      if (!match) return text || missing;
      const unit = { '': 'B', k: 'KiB', m: 'MiB', g: 'GiB' }[match[2].toLowerCase()];
      return `${match[1]} ${unit}`;
    },
  };

  // A measure is a way to read and print one number of a direction.
  const measures = {
    iops: { name: 'IOPS', of: (direction) => direction.iops, series: (timeline) => timeline.iops, text: format.iops, axis: format.count },
    bandwidth: { name: 'Throughput', of: (direction) => direction.bandwidth, series: (timeline) => timeline.bandwidth, text: format.bandwidth, axis: format.bandwidth },
  };
  const throughputMeasure = (test) => (test.metricKind === 'bandwidth' ? measures.bandwidth : measures.iops);

  const sentence = (text) => (text ? text.charAt(0).toUpperCase() + text.slice(1) : text);

  // "read.p99" reads as "Read p99 latency", "total.iops" as "Total IOPS".
  function metricName(metric) {
    const [direction, measure] = metric.split('.');
    const measureName = measure === 'iops' ? 'IOPS' : measure === 'bandwidth' ? 'throughput' : `${measure} latency`;
    return `${sentence(direction)} ${measureName}`;
  }

  const metricText = (kind, value) => {
    if (kind === 'bandwidth') return format.bandwidth(value);
    if (kind === 'latency') return format.latency(value);
    return format.iops(value);
  };

  // ---------------------------------------------------------------
  // Theme. Colours live in the style sheet; charts read them when they
  // render, so light and dark each use their own validated steps.
  // ---------------------------------------------------------------

  let chrome = null;
  const readChrome = () => {
    const style = getComputedStyle(document.documentElement);
    const read = (name) => style.getPropertyValue(name).trim();
    chrome = {
      surface: read('--surface'),
      ink1: read('--ink-1'),
      ink2: read('--ink-2'),
      grid: read('--grid'),
      axis: read('--axis'),
      border: read('--border'),
      font: read('--font'),
      series: Array.from({ length: 8 }, (_, index) => read(`--series-${index + 1}`)),
    };
  };
  const runColour = (runIndex) => chrome.series[runIndex % chrome.series.length];

  // ---------------------------------------------------------------
  // DOM helpers.
  // ---------------------------------------------------------------

  function h(tag, props, ...children) {
    const node = document.createElement(tag);
    for (const [key, value] of Object.entries(props || {})) {
      if (value === null || value === undefined || value === false) continue;
      if (key === 'className') node.className = value;
      else if (key === 'text') node.textContent = value;
      else if (key === 'dataset') Object.assign(node.dataset, value);
      else if (key === 'cssVars') Object.entries(value).forEach(([name, cssValue]) => node.style.setProperty(name, cssValue));
      else if (key.startsWith('on')) node.addEventListener(key.slice(2), value);
      else node.setAttribute(key, value === true ? '' : String(value));
    }
    for (const child of children.flat(Infinity)) {
      if (child === null || child === undefined || child === false) continue;
      node.append(child instanceof Node ? child : document.createTextNode(String(child)));
    }
    return node;
  }

  const swatch = (runIndex) => h('span', { className: 'swatch', cssVars: { '--swatch': `var(--series-${(runIndex % 8) + 1})` }, 'aria-hidden': 'true' });
  const runCell = (runIndex) => h('span', { className: 'run-cell' }, swatch(runIndex), model.runs[runIndex].label);
  const slug = (text) => text.replace(/[^a-z0-9]+/gi, '-').replace(/^-|-$/g, '').toLowerCase();
  const cardId = (testId) => `test-${slug(testId)}`;

  function notice(kind, title, text) {
    const icon = kind === 'critical' ? '!' : 'i';
    return h('div', { className: `notice ${kind}`, role: kind === 'critical' ? 'alert' : null },
      h('span', { className: 'icon', 'aria-hidden': 'true', text: icon }),
      h('p', null, h('strong', { text: title }), text ? ` ${text}` : ''));
  }

  // ---------------------------------------------------------------
  // Chart hub: creates charts when they scroll near the viewport,
  // redraws them on state changes and spreads run focus.
  // ---------------------------------------------------------------

  const hub = {
    entries: [],
    refreshers: [],
    connectedGroups: new Set(),
    observer: null,

    add(container, build, group) {
      const entry = { container, build, group, chart: null, visible: false };
      container._hubEntry = entry;
      this.entries.push(entry);
      this.observer.observe(container);
    },

    // Tables and notes that depend on state register a refresher.
    onRefresh(refresh) {
      this.refreshers.push(refresh);
      refresh();
    },

    start() {
      this.observer = new IntersectionObserver((records) => {
        for (const record of records) {
          const entry = record.target._hubEntry;
          entry.visible = record.isIntersecting;
          if (record.isIntersecting && !entry.chart) this.create(entry);
        }
      }, { rootMargin: '400px 0px' });

      const resizeObserver = new ResizeObserver((records) => {
        for (const record of records) {
          const entry = record.target._hubEntry;
          if (entry && entry.chart) entry.chart.resize();
        }
      });
      this.resizeObserver = resizeObserver;
    },

    create(entry) {
      entry.chart = echarts.init(entry.container, null, { renderer: 'svg' });
      if (entry.group) {
        entry.chart.group = entry.group;
        if (!this.connectedGroups.has(entry.group)) {
          echarts.connect(entry.group);
          this.connectedGroups.add(entry.group);
        }
      }
      entry.chart.on('mouseover', (params) => {
        const runIndex = runOfSeriesId(params.seriesId);
        if (runIndex !== null) this.focus(runIndex);
      });
      entry.chart.on('mouseout', () => this.focus(null));
      entry.chart.on('click', (params) => {
        const testId = params.data && params.data.testId;
        if (testId) jumpToTest(testId);
      });
      this.resizeObserver.observe(entry.container);
      this.render(entry);
    },

    render(entry) {
      entry.chart.setOption(entry.build(), { notMerge: true });
    },

    // Redraws every created chart and reruns every refresher.
    refresh() {
      for (const entry of this.entries) {
        if (entry.chart) this.render(entry);
      }
      for (const refresh of this.refreshers) refresh();
    },

    focus(runIndex) {
      if (state.focusedRun === runIndex) return;
      state.focusedRun = runIndex;
      for (const entry of this.entries) {
        if (!entry.chart || !entry.visible) continue;
        entry.chart.dispatchAction({ type: 'downplay' });
        if (runIndex !== null) entry.chart.dispatchAction({ type: 'highlight', seriesId: runSeriesId(runIndex) });
      }
      for (const node of document.querySelectorAll('[data-run]')) {
        node.classList.toggle('is-focused', Number(node.dataset.run) === runIndex);
      }
    },
  };

  function chartFigure(caption, note, build, options = {}) {
    const canvas = h('div', {
      className: `chart-canvas${options.tall ? ' tall' : ''}`,
      role: 'img',
      'aria-label': `${caption}. The data table below lists the same values.`,
    });
    if (options.height) canvas.style.height = `${options.height}px`;
    hub.add(canvas, build, options.group || null);

    // A note given as a function follows the shared state, for example
    // the selected percentile.
    const noteNode = note ? h('span', { className: 'caption-note' }) : null;
    if (typeof note === 'function') hub.onRefresh(() => { noteNode.textContent = ` · ${note()}`; });
    else if (note) noteNode.textContent = ` · ${note}`;
    return h('figure', { className: 'chart' }, h('figcaption', null, caption, noteNode), canvas);
  }

  function jumpToTest(testId) {
    const card = document.getElementById(cardId(testId));
    if (!card) return;
    card.scrollIntoView({ behavior: 'smooth', block: 'start' });
    card.classList.add('is-flashing');
    setTimeout(() => card.classList.remove('is-flashing'), 1600);
  }

  // ---------------------------------------------------------------
  // Shared chart pieces. Thin marks, hairline grid, recessive axes.
  // ---------------------------------------------------------------

  const baseOption = () => ({
    animation: false,
    textStyle: { fontFamily: chrome.font, color: chrome.ink2 },
    grid: { left: 8, right: 24, top: 16, bottom: 8 },
  });

  const valueAxis = ({ name, formatter, log, logBase, min, max, inverse, scale } = {}) => ({
    type: log ? 'log' : 'value',
    logBase: log ? logBase || 10 : undefined,
    scale,
    name,
    nameLocation: 'middle',
    nameGap: 26,
    nameTextStyle: { color: chrome.ink2 },
    min,
    max,
    inverse,
    axisLine: { show: false },
    axisTick: { show: false },
    axisLabel: { color: chrome.ink2, formatter, hideOverlap: true },
    splitLine: { lineStyle: { color: chrome.grid, width: 1 } },
  });

  // Latency spans decades between QD1 and QD64 or p50 and p99.99, so it
  // gets a log axis. Within one decade a linear axis from zero reads
  // better and shows more ticks.
  function latencyAxis(values) {
    const finite = values.filter((value) => isNumber(value) && value > 0);
    const spread = finite.length ? Math.max(...finite) / Math.min(...finite) : 1;
    return spread >= 20
      ? valueAxis({ log: true, formatter: format.latency })
      : valueAxis({ min: 0, formatter: format.latency });
  }

  const categoryAxis = ({ data, name, inverse } = {}) => ({
    type: 'category',
    data,
    name,
    inverse,
    nameLocation: 'middle',
    nameGap: 26,
    nameTextStyle: { color: chrome.ink2 },
    axisLine: { lineStyle: { color: chrome.axis } },
    axisTick: { show: false },
    axisLabel: { color: chrome.ink2, hideOverlap: true },
  });

  // Tooltips lead with the value and follow with the run, keyed by a
  // short stroke of the run's colour.
  function tooltipBox(title, rows) {
    return h('div', { className: 'tip' },
      title ? h('div', { className: 'tip-title', text: title }) : null,
      rows.map((row) => h('div', { className: 'tip-row' },
        h('span', { className: 'line-key', style: `background:${row.colour}` }),
        h('strong', { text: row.value }),
        h('span', { className: 'tip-label', text: row.label }))));
  }

  const tooltipFrame = () => ({
    backgroundColor: chrome.surface,
    borderColor: chrome.grid,
    borderWidth: 1,
    padding: [8, 10],
    textStyle: { color: chrome.ink1, fontFamily: chrome.font, fontSize: 12 },
    extraCssText: 'box-shadow: 0 2px 8px rgba(0,0,0,0.12);',
  });

  function axisTooltip(titleOf, valueOf) {
    return {
      ...tooltipFrame(),
      trigger: 'axis',
      axisPointer: { type: 'line', lineStyle: { color: chrome.axis, width: 1 } },
      formatter: (params) => {
        const list = Array.isArray(params) ? params : [params];
        if (list.length === 0) return '';
        const rows = list
          .filter((item) => runOfSeriesId(item.seriesId) !== null)
          .map((item) => ({ colour: item.color, value: valueOf(item), label: item.seriesName }));
        return tooltipBox(titleOf(list[0]), rows);
      },
    };
  }

  function itemTooltip(describe) {
    return {
      ...tooltipFrame(),
      trigger: 'item',
      formatter: (item) => {
        const { title, value } = describe(item);
        return tooltipBox(title, [{ colour: item.color, value, label: item.seriesName }]);
      },
    };
  }

  // Data items are numbers, [x, y] pairs or { value } objects.
  const plottedValue = (item) => {
    const value = item && typeof item === 'object' && 'value' in item ? item.value : item;
    return Array.isArray(value) ? value[1] : value;
  };

  function lineSeries(runIndex, data, extra = {}) {
    const colour = runColour(runIndex);
    // Short series show their points; a lone point has no line to show.
    const pointCount = data.filter((item) => isNumber(plottedValue(item))).length;
    return {
      id: runSeriesId(runIndex),
      name: model.runs[runIndex].label,
      type: 'line',
      data,
      symbol: 'circle',
      symbolSize: 8,
      showSymbol: pointCount <= 24,
      connectNulls: false,
      lineStyle: { width: 2, color: colour, cap: 'round', join: 'round' },
      itemStyle: { color: colour, borderColor: chrome.surface, borderWidth: 2 },
      emphasis: { focus: 'series', blurScope: 'coordinateSystem', lineStyle: { width: 2 } },
      blur: { lineStyle: { opacity: 0.2 }, itemStyle: { opacity: 0.2 } },
      ...extra,
    };
  }

  // Direct end labels name the lines when there are few runs; labels
  // that would overlap are hidden and the chips and tooltip carry them.
  const endLabel = (runIndex) => {
    if (visibleRuns().length < 2 || visibleRuns().length > 4) return {};
    return {
      endLabel: { show: true, formatter: model.runs[runIndex].label, color: chrome.ink2, distance: 6 },
      labelLayout: { hideOverlap: true },
    };
  };

  function dotSeries(runIndex, data, extra = {}) {
    const colour = runColour(runIndex);
    return {
      id: runSeriesId(runIndex),
      name: model.runs[runIndex].label,
      type: 'scatter',
      data,
      symbolSize: 11,
      itemStyle: { color: colour, borderColor: chrome.surface, borderWidth: 2 },
      emphasis: { focus: 'series', blurScope: 'coordinateSystem', scale: 1.3 },
      blur: { itemStyle: { opacity: 0.2 } },
      cursor: 'pointer',
      ...extra,
    };
  }

  const zoomControls = () => [
    { type: 'inside', xAxisIndex: 0, filterMode: 'none', zoomOnMouseWheel: 'shift', moveOnMouseMove: false, moveOnMouseWheel: false },
    {
      type: 'slider',
      xAxisIndex: 0,
      filterMode: 'none',
      height: 14,
      bottom: 2,
      showDetail: false,
      borderColor: chrome.grid,
      fillerColor: 'rgba(128,128,128,0.12)',
      backgroundColor: 'transparent',
      dataBackground: { lineStyle: { color: chrome.axis, width: 1 }, areaStyle: { color: chrome.grid } },
      handleStyle: { color: chrome.surface, borderColor: chrome.axis },
      moveHandleSize: 0,
    },
  ];

  // ---------------------------------------------------------------
  // Data access.
  // ---------------------------------------------------------------

  const testById = new Map(model.tests.map((test) => [test.id, test]));
  const resultOf = (test, runIndex) => test.results[runIndex] || null;
  const groupOf = (result, name) => (result ? result.groups.find((group) => group.name === name) || null : null);
  const directionOf = (group, name) => (group ? group.directions.find((direction) => direction.name === name) || null : null);
  const latencyAt = (direction) => (direction ? direction.latency.percentiles[state.percentileIndex] : null);

  // The directions present anywhere in a test, in a fixed order.
  function directionsOf(test, filter = () => true) {
    const order = ['read', 'write', 'trim', 'sync'];
    const present = new Set();
    for (const result of test.results) {
      for (const group of (result && result.groups) || []) {
        for (const direction of group.directions) {
          if (filter(direction)) present.add(direction.name);
        }
      }
    }
    return order.filter((name) => present.has(name));
  }

  // Sweep points are aligned by group name; the label comes from the
  // first run that has the group.
  function sweepLabels(test) {
    return test.groups.map((name) => {
      for (const result of test.results) {
        const group = groupOf(result, name);
        if (group && group.sweepValue) {
          return test.sweep === 'bs' ? format.blockSize(group.sweepValue) : group.sweepValue;
        }
      }
      return name;
    });
  }

  const sweepAxisName = { iodepth: 'Queue depth per job', numjobs: 'Job count', bs: 'Block size' };

  function groupThroughput(group, measure) {
    if (!group) return null;
    let total = null;
    for (const direction of group.directions) {
      if (direction.name === 'sync') continue;
      total = (total || 0) + measure.of(direction);
    }
    return total;
  }

  function paramsText(group) {
    if (!group) return '';
    const params = group.params;
    const parts = [];
    if (params.rw) parts.push(params.rwmixread && params.rw.includes('rw') ? `${params.rw} ${params.rwmixread}/${100 - Number(params.rwmixread)}` : params.rw);
    if (params.bs) parts.push(format.blockSize(params.bs));
    if (params.iodepth) parts.push(`QD${params.iodepth}`);
    if (params.numjobs) parts.push(params.numjobs === '1' ? '1 job' : `${params.numjobs} jobs`);
    if (params.ioengine) parts.push(params.ioengine);
    if (params.direct !== undefined) parts.push(params.direct === '1' ? 'O_DIRECT' : 'buffered');
    if (params.sync) parts.push(params.sync);
    return parts.join(' · ');
  }

  // ---------------------------------------------------------------
  // Masthead and controls.
  // ---------------------------------------------------------------

  function renderMasthead() {
    const subtitle = isComparison
      ? `${runCount} runs, compared with ${model.runs[model.comparison.baseline].label}`
      : `${model.runs[0].profile.name} profile on ${model.runs[0].target.path}`;
    document.getElementById('report-subtitle').textContent = `${subtitle} · generated ${model.generatedAt.replace('T', ' ').replace('Z', ' UTC')}`;
    document.getElementById('colophon-text').textContent =
      `${model.tool}. Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6 bytes per second.`;
  }

  function renderRunFilter() {
    const container = document.getElementById('run-filter');
    container.append(h('span', { className: 'control-label', text: isComparison ? 'Runs' : 'Run' }));
    model.runs.forEach((run, runIndex) => {
      const chip = h('button', {
        type: 'button',
        className: 'run-chip',
        dataset: { run: String(runIndex) },
        'aria-pressed': 'true',
        title: isComparison ? 'Show or hide this run everywhere. Alt-click shows only this run.' : null,
        onclick: (event) => toggleRun(runIndex, event.altKey),
        onmouseenter: () => hub.focus(runIndex),
        onmouseleave: () => hub.focus(null),
        onfocus: () => hub.focus(runIndex),
        onblur: () => hub.focus(null),
      }, swatch(runIndex), run.label,
      isComparison && runIndex === model.comparison.baseline ? h('span', { className: 'baseline-tag', text: '(baseline)' }) : null);
      if (!isComparison) chip.disabled = true;
      container.append(chip);
    });
  }

  function toggleRun(runIndex, solo) {
    if (solo) {
      state.hidden = new Set(model.runs.map((_, index) => index).filter((index) => index !== runIndex));
    } else if (state.hidden.has(runIndex)) {
      state.hidden.delete(runIndex);
    } else if (visibleRuns().length > 1) {
      state.hidden.add(runIndex);
    }
    for (const chip of document.querySelectorAll('.run-chip')) {
      chip.setAttribute('aria-pressed', String(!state.hidden.has(Number(chip.dataset.run))));
    }
    hub.refresh();
  }

  function renderPercentileSelect() {
    const select = document.getElementById('percentile-select');
    model.percentiles.forEach((percent, index) => {
      select.append(h('option', { value: String(index), text: format.percentile(percent), selected: index === state.percentileIndex }));
    });
    select.addEventListener('change', () => {
      state.percentileIndex = Number(select.value);
      hub.refresh();
    });
  }

  function renderSectionSelect(sections) {
    const select = document.getElementById('section-select');
    for (const section of sections) select.append(h('option', { value: section.id, text: section.title }));
    select.addEventListener('change', () => {
      const target = document.getElementById(select.value);
      if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
    });
  }

  function watchTheme() {
    const buttons = document.querySelectorAll('[data-theme-choice]');
    const apply = (choice) => {
      if (choice === 'auto') document.documentElement.removeAttribute('data-theme');
      else document.documentElement.setAttribute('data-theme', choice);
      for (const button of buttons) button.setAttribute('aria-pressed', String(button.dataset.themeChoice === choice));
      readChrome();
      hub.refresh();
    };
    for (const button of buttons) button.addEventListener('click', () => apply(button.dataset.themeChoice));
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      readChrome();
      hub.refresh();
    });
  }

  // ---------------------------------------------------------------
  // Overview.
  // ---------------------------------------------------------------

  const entryLabel = (entry) => (entry.group ? `${entry.title} · ${entry.group}` : entry.title);
  const scoredEntries = () => model.comparison.entries.filter((entry) => entry.category !== 'prepare');

  function renderOverview() {
    const section = h('section', { className: 'category', id: 'overview' },
      h('div', { className: 'section-head' },
        h('h2', { text: 'Overview' }),
        h('p', { text: isComparison
          ? 'Scores are geometric means of each test\'s headline number relative to the baseline run; above 100 % is better. Latency tests count lower latency as better.'
          : 'Each test reports one headline number, declared in its job file. Click a point to jump to the test.' })));

    section.append(...runNotices());
    section.append(isComparison ? scoreTiles() : highlightTiles());
    if (isComparison) {
      section.append(h('div', { className: 'card' }, categoryScoreTable(), relativeChart()));
    }
    section.append(h('div', { className: 'card' },
      h('h3', { text: 'Headline results' }),
      h('p', { className: 'card-description', text: 'Log scales, so tests of very different speed fit on one axis. Hover for exact values; the tables in each test hold them too.' }),
      h('div', { className: 'chart-grid single' }, headlineCharts())));
    return section;
  }

  function runNotices() {
    const notices = [];
    for (const run of model.runs) {
      const prefix = isComparison ? `${run.label}: ` : '';
      for (const note of run.notes || []) notices.push(notice('warning', prefix + note, ''));
      if (run.status !== 'completed') notices.push(notice('warning', `${prefix}the run is ${run.status}.`, 'Only finished jobs are reported.'));
      for (const failed of run.failed) notices.push(notice('critical', `${prefix}${failed.id} did not complete.`, failed.reason));
      if (run.skipped.length > 0) {
        notices.push(notice('warning', `${prefix}${run.skipped.length} job(s) skipped.`,
          run.skipped.map((skipped) => `${skipped.id} (${skipped.reason})`).join('; ')));
      }
    }
    return notices;
  }

  function scoreTiles() {
    const tiles = h('div', { className: 'tiles' });
    hub.onRefresh(() => {
      tiles.replaceChildren(...visibleRuns().map((runIndex) => {
        const score = model.comparison.scores[runIndex];
        const isBaseline = runIndex === model.comparison.baseline;
        const value = isBaseline ? '100%' : format.percent(score.overall);
        const better = !isBaseline && isNumber(score.overall) && score.overall > 1;
        return h('div', { className: 'tile', dataset: { run: String(runIndex) } },
          h('div', { className: 'tile-label', text: isBaseline ? 'Baseline' : 'Overall vs baseline' }),
          h('div', { className: `tile-value${better ? ' delta-up' : ''}`, text: value }),
          h('div', { className: 'tile-note', text: `${score.entries} tests compared` }),
          h('div', { className: 'tile-run' }, swatch(runIndex), model.runs[runIndex].label));
      }));
    });
    return tiles;
  }

  // For a single run: the first headline of each category.
  function highlightTiles() {
    const tiles = h('div', { className: 'tiles' });
    const seen = new Set();
    for (const entry of scoredEntries()) {
      if (seen.has(entry.category) || !entry.values[0]) continue;
      seen.add(entry.category);
      const category = model.categories.find((item) => item.id === entry.category);
      tiles.append(h('button', {
        type: 'button',
        className: 'tile tile-button',
        onclick: () => jumpToTest(entry.testId),
      },
      h('div', { className: 'tile-label', text: category ? category.title : entry.category }),
      h('div', { className: 'tile-value', text: metricText(entry.metricKind, entry.values[0].value) }),
      h('div', { className: 'tile-note', text: `${entryLabel(entry)} (${entry.metric})` })));
    }
    return tiles;
  }

  function categoryScoreTable() {
    const wrapper = h('div', { className: 'table-scroll' });
    hub.onRefresh(() => {
      const runs = visibleRuns();
      const categories = [];
      for (const score of model.comparison.scores) {
        for (const category of score.categories) {
          if (!categories.some((item) => item.category === category.category)) categories.push(category);
        }
      }
      const header = h('tr', null, h('th', { text: 'Category' }), runs.map((runIndex) => h('th', { className: 'number' }, runCell(runIndex))));
      const rows = [{ category: 'overall', title: 'Overall' }, ...categories].map((category) => h('tr', null,
        h('td', { text: category.title }),
        runs.map((runIndex) => {
          const score = model.comparison.scores[runIndex];
          const value = category.category === 'overall' ? score.overall
            : (score.categories.find((item) => item.category === category.category) || {}).score;
          return h('td', { className: 'number', text: runIndex === model.comparison.baseline ? '100%' : format.percent(value) });
        })));
      wrapper.replaceChildren(h('h3', { text: 'Scores by category' }),
        h('table', { className: 'data' }, h('thead', null, header), h('tbody', null, rows)));
    });
    return wrapper;
  }

  function relativeChart() {
    const baseline = model.comparison.baseline;
    // Only tests that the baseline and at least one other run both have
    // can be compared.
    const entries = scoredEntries().filter((entry) =>
      entry.ratios.some((ratio, runIndex) => runIndex !== baseline && isNumber(ratio)));
    const labels = entries.map(entryLabel);
    const build = () => {
      const runs = visibleRuns().filter((runIndex) => runIndex !== baseline);
      const series = runs.map((runIndex) => dotSeries(runIndex, entries.map((entry, row) => {
        const ratio = entry.ratios[runIndex];
        return isNumber(ratio) ? { value: [ratio, row], testId: entry.testId } : null;
      }).filter(Boolean)));
      if (series.length > 0) {
        series[0].markLine = {
          symbol: 'none',
          silent: true,
          lineStyle: { color: chrome.axis, width: 1, type: 'solid' },
          // The category axis runs top to bottom, so "start" is the top,
          // clear of the tick labels.
          label: { formatter: model.runs[baseline].label, color: chrome.ink2, position: 'start' },
          data: [{ xAxis: 1 }],
        };
      }
      return {
        ...baseOption(),
        grid: { left: 8, right: 32, top: 28, bottom: 36 },
        xAxis: valueAxis({ log: true, logBase: 2, formatter: format.percent, name: `Relative to ${model.runs[baseline].label} (higher is better)` }),
        yAxis: categoryAxis({ data: labels, inverse: true }),
        tooltip: itemTooltip((item) => ({
          title: labels[item.value[1]],
          value: `${format.percent(item.value[0])} of baseline`,
        })),
        series,
      };
    };
    if (entries.length === 0) {
      return notice('warning', 'No test ran in both the baseline and another run.', 'Scores need tests in common.');
    }
    return h('div', { className: 'chart-grid single' },
      chartFigure('Tests relative to the baseline', 'one dot per run and test that both ran', build, { height: Math.max(220, entries.length * 26 + 80) }));
  }

  function headlineCharts() {
    const kinds = [
      { kind: 'bandwidth', caption: 'Throughput tests', note: 'higher is better' },
      { kind: 'iops', caption: 'IOPS tests', note: 'higher is better' },
      { kind: 'latency', caption: 'Latency tests', note: 'lower is better; percentile as declared by each test' },
    ];
    return kinds.map(({ kind, caption, note }) => {
      const entries = model.comparison.entries.filter((entry) => entry.metricKind === kind);
      if (entries.length === 0) return null;
      const labels = entries.map((entry) => `${entryLabel(entry)}${kind === 'latency' ? ` (${entry.metric.split('.')[1]})` : ''}`);
      const build = () => {
        const runs = visibleRuns();
        const labelValues = runs.length === 1;
        return {
          ...baseOption(),
          grid: { left: 8, right: labelValues ? 72 : 24, top: 8, bottom: 8 },
          xAxis: valueAxis({ log: true, formatter: (value) => metricText(kind, value) }),
          yAxis: categoryAxis({ data: labels, inverse: true }),
          tooltip: itemTooltip((item) => {
            const entry = entries[item.value[1]];
            const at = item.data.at ? ` at ${item.data.at}` : '';
            return { title: labels[item.value[1]], value: `${metricText(kind, item.value[0])}${at}` };
          }),
          series: runs.map((runIndex) => dotSeries(runIndex, entries.map((entry, row) => {
            const value = entry.values[runIndex];
            return value && isNumber(value.value) && value.value > 0 ? { value: [value.value, row], testId: entry.testId, at: value.at } : null;
          }).filter(Boolean), labelValues ? {
            label: { show: true, position: 'right', color: chrome.ink2, formatter: (item) => metricText(kind, item.value[0]) },
          } : {})),
        };
      };
      return chartFigure(caption, note, build, { height: Math.max(160, entries.length * 28 + 48) });
    });
  }

  // ---------------------------------------------------------------
  // Run details and drive health.
  // ---------------------------------------------------------------

  function renderRunDetails() {
    const section = h('section', { className: 'category', id: 'run-details' },
      h('div', { className: 'section-head' },
        h('h2', { text: 'Run details' }),
        h('p', { text: 'Where and how each run was measured. Compare runs only when the setup matches what you want to compare.' })));

    const rows = [
      ['Status', (run) => run.status],
      ['Started', (run) => run.startedAt],
      ['Duration', (run) => format.duration(run.durationS)],
      ['Profile', (run) => `${run.profile.name}, working set ${format.bytes(run.profile.sizeBytes)}`],
      ['Runtimes', (run) => Object.entries(run.profile.runtimes).map(([name, value]) => `${name} ${value}`).join(', ')],
      ['Ramp and settle', (run) => `ramp ${run.profile.rampTime}, settle ${run.profile.settleTime}`],
      ['I/O engine', (run) => run.ioengine],
      ['Target', (run) => `${run.target.path} (${run.target.kind})`],
      ['Filesystem', (run) => (run.target.fsType ? `${run.target.fsType}, ${run.target.mountOptions}` : missing)],
      ['Block device', (run) => run.target.device || 'none resolved'],
      ['Disks', (run) => run.target.disks.map((disk) => [
        disk.name, disk.model, disk.firmware && `firmware ${disk.firmware}`, disk.transport,
        format.bytes(disk.sizeBytes), disk.rotational ? 'rotational' : 'non-rotational',
        disk.scheduler && `scheduler ${disk.scheduler}`, disk.writeCache, disk.discard ? 'discard' : 'no discard',
      ].filter(Boolean).join(', ')).join('; ') || missing],
      ['Host', (run) => run.system.hostname],
      ['Operating system', (run) => `${run.system.os}, kernel ${run.system.kernel}`],
      ['CPU', (run) => `${run.system.cpuModel} (${run.system.cpus} CPUs)`],
      ['Memory', (run) => format.bytes(run.system.memoryBytes)],
      ['fio', (run) => run.system.fioVersion],
    ];

    const wrapper = h('div', { className: 'card' });
    hub.onRefresh(() => {
      const runs = visibleRuns();
      const header = h('tr', null, h('th', { text: '' }), runs.map((runIndex) => h('th', { dataset: { run: String(runIndex) } }, runCell(runIndex))));
      const body = rows.map(([name, read]) => h('tr', null,
        h('th', { text: name }),
        runs.map((runIndex) => h('td', { dataset: { run: String(runIndex) }, text: read(model.runs[runIndex]) || missing }))));
      wrapper.replaceChildren(h('div', { className: 'table-scroll' },
        h('table', { className: 'data' }, h('thead', null, header), h('tbody', null, body))),
      ...runs.map((runIndex) => healthDetails(runIndex)));
    });
    section.append(wrapper);
    return section;
  }

  function healthDetails(runIndex) {
    const run = model.runs[runIndex];
    if (run.health.length === 0) return null;
    return run.health.map((disk) => {
      const title = `Drive health of ${disk.disk}${isComparison ? ` (${run.label})` : ''}`;
      if (disk.error) return notice('warning', `${title}:`, disk.error);
      const changed = disk.changes.filter((change) => change.before !== change.after);
      const rows = [...changed, ...disk.changes.filter((change) => change.before === change.after)];
      return h('details', { className: 'data-view' },
        h('summary', { text: `${title}: ${changed.length} of ${disk.changes.length} smartctl values changed during the run` }),
        h('div', { className: 'table-scroll' }, h('table', { className: 'data' },
          h('thead', null, h('tr', null, ['Attribute', 'Before', 'After', 'Change'].map((name, index) => h('th', { className: index ? 'number' : null, text: name })))),
          h('tbody', null, rows.map((change) => h('tr', null,
            h('td', { text: change.name }),
            h('td', { className: 'number', text: String(change.before) }),
            h('td', { className: 'number', text: String(change.after) }),
            h('td', { className: 'number', text: change.before === change.after ? '' : String(change.after - change.before) })))))));
    });
  }

  // ---------------------------------------------------------------
  // Test cards.
  // ---------------------------------------------------------------

  function renderCategory(category) {
    const section = h('section', { className: 'category', id: `category-${slug(category.id)}` },
      h('div', { className: 'section-head' },
        h('h2', { text: category.title }),
        category.description ? h('p', { text: category.description }) : null));
    for (const testId of category.tests) section.append(renderTestCard(testById.get(testId)));
    return section;
  }

  function firstGroup(test) {
    for (const result of test.results) {
      if (result && result.groups.length > 0) return result.groups[0];
    }
    return null;
  }

  function renderTestCard(test) {
    const card = h('article', { className: 'card', id: cardId(test.id) },
      h('div', { className: 'card-head' }, h('h3', { text: test.title || test.id }), h('span', { className: 'card-id', text: test.id })),
      test.description ? h('p', { className: 'card-description', text: test.description }) : null,
      h('p', { className: 'params', text: [`Headline ${test.metric}`, test.sweep ? null : paramsText(firstGroup(test))].filter(Boolean).join(' · ') }));

    test.results.forEach((result, runIndex) => {
      if (result && result.status !== 'completed') {
        const prefix = isComparison ? `${model.runs[runIndex].label}: ` : '';
        card.append(notice('critical', `${prefix}${result.status}.`, result.reason));
      }
    });

    const hasData = test.results.some((result) => result && result.groups.length > 0);
    if (!hasData) return card;

    if (test.sweep) {
      card.append(sweepSummary(test));
      card.append(h('div', { className: 'chart-grid' }, sweepCharts(test)));
    } else {
      card.append(summaryTable(test, false));
      const comparisonBars = groupHeadlineChart(test);
      const distributions = distributionCharts(test);
      card.append(h('div', { className: 'chart-grid' }, comparisonBars, distributions));
      const timelines = timelineCharts(test);
      if (timelines.length > 0) {
        card.append(h('h4', { className: 'subhead' }, 'Over time',
          h('span', { className: 'caption-note', text: ' · these charts share their pointer and zoom: drag a slider, or Shift + scroll' })));
        card.append(h('div', { className: 'chart-grid pairs' }, timelines));
      }
      card.append(analysisNotes(test));
    }

    card.append(h('details', { className: 'data-view' },
      h('summary', { text: 'Data table: every group, direction and percentile' }),
      summaryTable(test, true)));
    return card;
  }

  // One row per visible run, group and direction. The compact form shows
  // the selected percentile; the full form shows all of them.
  function summaryTable(test, full) {
    const wrapper = h('div', { className: 'table-scroll' });
    const multipleGroups = test.groups.length > 1;
    hub.onRefresh(() => {
      const percentiles = full ? model.percentiles.map((_, index) => index) : [model.percentiles.indexOf(50), state.percentileIndex];
      const uniquePercentiles = [...new Set(percentiles)].filter((index) => index >= 0);
      const header = h('tr', null,
        h('th', { text: 'Run' }),
        multipleGroups ? h('th', { text: test.sweep ? sweepAxisName[test.sweep] : 'Group' }) : null,
        h('th', { text: 'Direction' }),
        h('th', { className: 'number', text: 'IOPS' }),
        h('th', { className: 'number', text: 'Throughput' }),
        h('th', { className: 'number', text: 'Mean' }),
        uniquePercentiles.map((index) => h('th', {
          className: `number${index === state.percentileIndex ? ' is-selected-percentile' : ''}`,
          text: format.percentile(model.percentiles[index]),
        })),
        h('th', { className: 'number', text: 'Max' }),
        full ? [h('th', { className: 'number', text: 'Min' }), h('th', { className: 'number', text: 'Std dev' }), h('th', { className: 'number', text: 'Samples' })] : null,
        h('th', { className: 'number', text: 'CPU usr/sys' }));

      const rows = [];
      for (const runIndex of visibleRuns()) {
        const result = resultOf(test, runIndex);
        if (!result) continue;
        const labels = test.sweep ? sweepLabels(test) : test.groups;
        test.groups.forEach((groupName, groupIndex) => {
          const group = groupOf(result, groupName);
          if (!group) return;
          for (const direction of group.directions) {
            const isSync = direction.name === 'sync';
            rows.push(h('tr', { dataset: { run: String(runIndex) }, onmouseenter: () => hub.focus(runIndex), onmouseleave: () => hub.focus(null) },
              h('td', null, runCell(runIndex)),
              multipleGroups ? h('td', { text: labels[groupIndex] }) : null,
              h('td', { text: direction.name }),
              h('td', { className: 'number', text: isSync ? missing : format.count(direction.iops) }),
              h('td', { className: 'number', text: isSync ? missing : format.bandwidth(direction.bandwidth) }),
              h('td', { className: 'number', text: format.latency(direction.latency.mean) }),
              uniquePercentiles.map((index) => h('td', {
                className: `number${index === state.percentileIndex ? ' is-selected-percentile' : ''}`,
                text: format.latency(direction.latency.percentiles[index]),
              })),
              h('td', { className: 'number', text: format.latency(direction.latency.max) }),
              full ? [
                h('td', { className: 'number', text: format.latency(direction.latency.min) }),
                h('td', { className: 'number', text: format.latency(direction.latency.stdDev) }),
                h('td', { className: 'number', text: format.count(direction.latency.samples) }),
              ] : null,
              h('td', { className: 'number', text: `${trim(group.userCpu, 1)}% / ${trim(group.systemCpu, 1)}%` })));
          }
        });
      }
      wrapper.replaceChildren(h('table', { className: 'data' }, h('thead', null, header), h('tbody', null, rows)));
    });
    return wrapper;
  }

  // The best point of a sweep, per run.
  function sweepSummary(test) {
    const wrapper = h('div', { className: 'table-scroll' });
    const entry = model.comparison.entries.find((item) => item.testId === test.id);
    if (!entry) return wrapper;
    hub.onRefresh(() => {
      const rows = visibleRuns().filter((runIndex) => entry.values[runIndex]).map((runIndex) => {
        const value = entry.values[runIndex];
        return h('tr', { dataset: { run: String(runIndex) } },
          h('td', null, runCell(runIndex)),
          h('td', { className: 'number', text: metricText(entry.metricKind, value.value) }),
          h('td', { text: test.sweep === 'bs' ? format.blockSize(value.at) : value.at }));
      });
      wrapper.replaceChildren(h('table', { className: 'data' },
        h('thead', null, h('tr', null, h('th', { text: 'Run' }), h('th', { className: 'number', text: `Best ${entry.metric}` }), h('th', { text: `At ${sweepAxisName[test.sweep].toLowerCase()}` }))),
        h('tbody', null, rows)));
    });
    return wrapper;
  }

  function sweepCharts(test) {
    const labels = sweepLabels(test);
    const measure = throughputMeasure(test);
    const axisName = sweepAxisName[test.sweep];
    const group = `sweep:${test.id}`;

    const throughput = () => ({
      ...baseOption(),
      grid: { left: 8, right: 24, top: 16, bottom: 30 },
      xAxis: categoryAxis({ data: labels, name: axisName }),
      yAxis: valueAxis({ formatter: measure.axis, min: 0 }),
      tooltip: axisTooltip((item) => `${axisName} ${item.name}`, (item) => measure.text(item.value)),
      series: visibleRuns().map((runIndex) => lineSeries(runIndex,
        test.groups.map((name) => groupThroughput(groupOf(resultOf(test, runIndex), name), measure)), endLabel(runIndex))),
    });

    const latency = (directionName) => () => {
      const values = visibleRuns().map((runIndex) =>
        test.groups.map((name) => latencyAt(directionOf(groupOf(resultOf(test, runIndex), name), directionName))));
      return {
        ...baseOption(),
        grid: { left: 8, right: 24, top: 16, bottom: 30 },
        xAxis: categoryAxis({ data: labels, name: axisName }),
        yAxis: latencyAxis(values.flat()),
        tooltip: axisTooltip((item) => `${axisName} ${item.name} · ${directionName} ${format.percentile(selectedPercentile())}`, (item) => format.latency(item.value)),
        series: visibleRuns().map((runIndex, position) => lineSeries(runIndex, values[position], endLabel(runIndex))),
      };
    };

    // Latency against throughput shows where queueing starts to cost
    // latency without buying throughput: the knee of the curve.
    const knee = (directionName) => () => {
      const points = visibleRuns().map((runIndex) => test.groups.map((name, index) => {
        const sweepGroup = groupOf(resultOf(test, runIndex), name);
        const throughputValue = groupThroughput(sweepGroup, measure);
        const latencyValue = latencyAt(directionOf(sweepGroup, directionName));
        return isNumber(throughputValue) && isNumber(latencyValue) ? { value: [throughputValue, latencyValue], label: labels[index] } : null;
      }).filter(Boolean));
      return {
        ...baseOption(),
        grid: { left: 8, right: 24, top: 16, bottom: 30 },
        xAxis: valueAxis({ formatter: measure.axis, name: directions.length > 1 ? `${measure.name}, all directions` : measure.name, min: 0 }),
        yAxis: latencyAxis(points.flat().map((point) => point.value[1])),
        tooltip: itemTooltip((item) => ({
          title: `${axisName} ${item.data.label}`,
          value: `${measure.text(item.value[0])} at ${format.latency(item.value[1])} ${format.percentile(selectedPercentile())}`,
        })),
        series: visibleRuns().map((runIndex, position) => lineSeries(runIndex, points[position], { showSymbol: true })),
      };
    };

    const directions = directionsOf(test, (direction) => direction.name !== 'sync');
    const summed = directions.length > 1 ? 'all directions summed' : null;
    const measureName = measure === measures.iops ? 'IOPS' : 'throughput';
    return [
      chartFigure(`${sentence(measureName)} by ${axisName.toLowerCase()}`, summed, throughput, { group }),
      ...directions.map((name) => chartFigure(`${sentence(name)} latency by ${axisName.toLowerCase()}`, () => format.percentile(selectedPercentile()), latency(name), { group })),
      ...directions.slice(0, 1).map((name) => chartFigure(`${sentence(name)} latency against ${measureName}`, 'each point is one sweep step', knee(name))),
    ];
  }

  // Bars of the headline metric per group, when a test has several.
  function groupHeadlineChart(test) {
    const entries = model.comparison.entries.filter((entry) => entry.testId === test.id && entry.group);
    if (entries.length < 2) return null;
    const kind = entries[0].metricKind;
    const labels = entries.map((entry) => entry.group);
    const build = () => {
      const runs = visibleRuns();
      return {
        ...baseOption(),
        grid: { left: 8, right: runs.length <= 2 ? 72 : 24, top: 8, bottom: 8 },
        xAxis: valueAxis({ formatter: (value) => metricText(kind, value), min: 0 }),
        yAxis: categoryAxis({ data: labels, inverse: true }),
        tooltip: itemTooltip((item) => ({ title: item.name, value: metricText(kind, item.value) })),
        series: runs.map((runIndex) => ({
          id: runSeriesId(runIndex),
          name: model.runs[runIndex].label,
          type: 'bar',
          data: entries.map((entry) => (entry.values[runIndex] ? entry.values[runIndex].value : null)),
          barMaxWidth: 24,
          barGap: '10%',
          itemStyle: { color: runColour(runIndex), borderRadius: [0, 4, 4, 0] },
          emphasis: { focus: 'series', blurScope: 'coordinateSystem' },
          blur: { itemStyle: { opacity: 0.2 } },
          label: runs.length <= 2 ? { show: true, position: 'right', color: chrome.ink2, formatter: (item) => metricText(kind, item.value) } : { show: false },
        })),
      };
    };
    return chartFigure(`${metricName(entries[0].metric)} by group`, kind === 'latency' ? 'lower is better' : 'higher is better', build, { height: Math.max(150, labels.length * (visibleRuns().length * 26 + 20) + 24) });
  }

  // Percentile curves on a "nines" axis: 90, 99, 99.9 ... are evenly
  // spaced, so the tail gets as much room as the median.
  const ninesOf = (percent) => 1 / (1 - percent / 100);
  const percentOfNines = (nines) => 100 * (1 - 1 / nines);

  function distributionCharts(test) {
    const pairs = [];
    for (const groupName of test.groups) {
      for (const directionName of directionsOf(test)) {
        const present = test.results.some((result) => directionOf(groupOf(result, groupName), directionName));
        if (present) pairs.push([groupName, directionName]);
      }
    }
    return pairs.slice(0, 6).map(([groupName, directionName]) => {
      const build = () => {
        const series = visibleRuns().map((runIndex) => {
          const direction = directionOf(groupOf(resultOf(test, runIndex), groupName), directionName);
          const curve = direction ? direction.latency.curve.map(([percent, latency]) => [ninesOf(percent), latency]) : [];
          return lineSeries(runIndex, curve, { showSymbol: false, ...endLabel(runIndex) });
        });
        if (series.length > 0) {
          series[0].markLine = {
            symbol: 'none',
            silent: true,
            lineStyle: { color: chrome.axis, width: 1, type: 'solid' },
            label: { formatter: format.percentile(selectedPercentile()), color: chrome.ink2 },
            data: [{ xAxis: ninesOf(selectedPercentile()) }],
          };
        }
        return {
          ...baseOption(),
          grid: { left: 8, right: 24, top: 20, bottom: 30 },
          xAxis: {
            ...valueAxis({ log: true, min: 1, formatter: (value) => format.percentile(percentOfNines(value)), name: 'Percentile' }),
            // End at the decade that holds the last point, not at p99.9999.
            max: (extent) => 10 ** Math.max(1, Math.ceil(Math.log10(extent.max))),
          },
          yAxis: latencyAxis(series.flatMap((item) => item.data.map((point) => point[1]))),
          tooltip: axisTooltip((item) => format.percentile(percentOfNines(item.value[0])), (item) => format.latency(item.value[1])),
          series,
        };
      };
      const note = test.groups.length > 1 ? `${groupName}, completion latency by percentile` : 'completion latency by percentile';
      return chartFigure(`${sentence(directionName)} latency distribution`, note, build);
    });
  }

  function timelineCharts(test) {
    const measure = throughputMeasure(test);
    const group = `time:${test.id}`;
    const charts = [];

    const end = timelineEnd(test);
    const timeFormat = end >= 120 ? format.clock : format.seconds;
    const timeAxis = () => valueAxis({ formatter: timeFormat, min: 0, max: end });
    const timeGrid = { left: 8, right: 24, top: 16, bottom: 44 };

    for (const groupName of test.groups) {
      for (const directionName of directionsOf(test, (direction) => direction.timeline)) {
        const timelines = () => visibleRuns().map((runIndex) => {
          const direction = directionOf(groupOf(resultOf(test, runIndex), groupName), directionName);
          return { runIndex, timeline: direction && direction.timeline };
        }).filter((item) => item.timeline && item.timeline.t.length > 1);
        if (!test.results.some((result) => {
          const direction = directionOf(groupOf(result, groupName), directionName);
          return direction && direction.timeline && direction.timeline.t.length > 1;
        })) continue;

        const groupNote = test.groups.length > 1 ? groupName : null;
        const measureName = measure === measures.iops ? 'IOPS' : 'throughput';
        charts.push(chartFigure(`${sentence(directionName)} ${measureName} over time`, groupNote, () => ({
          ...baseOption(),
          grid: timeGrid,
          xAxis: timeAxis(),
          yAxis: valueAxis({ formatter: measure.axis, min: 0 }),
          dataZoom: zoomControls(),
          tooltip: axisTooltip((item) => timeFormat(item.value[0]), (item) => measure.text(item.value[1])),
          series: timelines().map(({ runIndex, timeline }) => lineSeries(runIndex,
            timeline.t.map((time, index) => [time, measure.series(timeline)[index]]), {
              markLine: cliffMarker(timeline.analysis),
            })),
        }), { group }));

        const latencyNote = () => [groupNote, format.percentile(selectedPercentile())].filter(Boolean).join(', ');
        charts.push(chartFigure(`${sentence(directionName)} latency over time`, latencyNote, () => {
          const series = timelines().map(({ runIndex, timeline }) => lineSeries(runIndex,
            timeline.t.map((time, index) => [time, timeline.latency[state.percentileIndex][index]])));
          return {
            ...baseOption(),
            grid: timeGrid,
            xAxis: timeAxis(),
            yAxis: latencyAxis(series.flatMap((item) => item.data.map((point) => point[1]))),
            dataZoom: zoomControls(),
            tooltip: axisTooltip((item) => timeFormat(item.value[0]), (item) => format.latency(item.value[1])),
            series,
          };
        }, { group }));
      }
    }

    const monitored = test.results.some((result) => result && result.monitor && result.monitor.t.length > 1);
    if (monitored) {
      const monitorSeries = (pick) => visibleRuns().map((runIndex) => {
        const result = resultOf(test, runIndex);
        const monitor = result && result.monitor;
        return monitor ? lineSeries(runIndex, monitor.t.map((time, index) => [time, pick(monitor)[index]])) : null;
      }).filter(Boolean);

      charts.push(chartFigure('Device utilisation', 'share of time with I/O in flight', () => ({
        ...baseOption(),
        grid: timeGrid,
        xAxis: timeAxis(),
        yAxis: valueAxis({ min: 0, max: 100, formatter: (value) => `${value}%` }),
        dataZoom: zoomControls(),
        tooltip: axisTooltip((item) => timeFormat(item.value[0]), (item) => `${trim(item.value[1], 1)}%`),
        series: monitorSeries((monitor) => monitor.util),
      }), { group }));

      const hasTemperature = test.results.some((result) => result && result.monitor && result.monitor.temperature.some(isNumber));
      if (hasTemperature) {
        charts.push(chartFigure('Drive temperature', 'hottest sensor; watch for throttling', () => ({
          ...baseOption(),
          grid: timeGrid,
          xAxis: timeAxis(),
          yAxis: valueAxis({ scale: true, formatter: (value) => `${value} °C` }),
          dataZoom: zoomControls(),
          tooltip: axisTooltip((item) => timeFormat(item.value[0]), (item) => `${trim(item.value[1], 1)} °C`),
          series: monitorSeries((monitor) => monitor.temperature),
        }), { group }));
      }
    }
    return charts;
  }

  // The last sample time of any timeline or device sample of a test.
  function timelineEnd(test) {
    let end = 0;
    for (const result of test.results) {
      if (!result) continue;
      for (const group of result.groups) {
        for (const direction of group.directions) {
          const times = direction.timeline ? direction.timeline.t : [];
          if (times.length) end = Math.max(end, times[times.length - 1]);
        }
      }
      const monitorTimes = result.monitor ? result.monitor.t : [];
      if (monitorTimes.length) end = Math.max(end, monitorTimes[monitorTimes.length - 1]);
    }
    return Math.ceil(end);
  }

  function cliffMarker(analysis) {
    if (!analysis || !analysis.cliff) return undefined;
    return {
      symbol: 'none',
      silent: true,
      lineStyle: { color: chrome.axis, width: 1, type: 'solid' },
      label: { formatter: `drop after ${format.decimalBytes(analysis.cliff.bytesBefore)}`, color: chrome.ink2, position: 'insideEndTop' },
      data: [{ xAxis: analysis.cliff.timeS }],
    };
  }

  // Plain-language reading of the time series analysis.
  function analysisNotes(test) {
    const wrapper = h('div', { className: 'analysis' });
    hub.onRefresh(() => {
      const items = [];
      for (const runIndex of visibleRuns()) {
        const result = resultOf(test, runIndex);
        for (const group of (result && result.groups) || []) {
          for (const direction of group.directions) {
            const analysis = direction.timeline && direction.timeline.analysis;
            if (!analysis) continue;
            const text = analysis.measure === 'bandwidth' ? format.bandwidth : format.iops;
            const where = [isComparison ? model.runs[runIndex].label : null, test.groups.length > 1 ? group.name : null, direction.name].filter(Boolean).join(' · ');
            let sentence = `${where}: started at ${text(analysis.initialMedian)} and settled at ${text(analysis.steadyMedian)} (median of the second half). ` +
              `The slowest 1 % of seconds ran at ${format.percent(analysis.consistency)} of that median.`;
            sentence += analysis.cliff
              ? ` Throughput dropped for good after ${format.duration(analysis.cliff.timeS)}, once ${format.decimalBytes(analysis.cliff.bytesBefore)} had been transferred; for writes this approximates the size of the drive's fast write cache.`
              : ' No lasting drop.';
            items.push(h('li', { dataset: { run: String(runIndex) }, text: sentence }));
          }
        }
      }
      wrapper.replaceChildren(...(items.length ? [h('strong', { text: 'Consistency' }), h('ul', null, items)] : []));
    });
    return wrapper;
  }

  // ---------------------------------------------------------------
  // Boot.
  // ---------------------------------------------------------------

  readChrome();
  hub.start();
  renderMasthead();
  renderRunFilter();
  renderPercentileSelect();
  watchTheme();

  const main = document.getElementById('report');
  const sections = [{ id: 'overview', title: 'Overview' }];
  main.append(renderOverview());
  for (const category of model.categories) {
    main.append(renderCategory(category));
    sections.push({ id: `category-${slug(category.id)}`, title: category.title });
  }
  main.append(renderRunDetails());
  sections.push({ id: 'run-details', title: 'Run details' });
  renderSectionSelect(sections);
})();
