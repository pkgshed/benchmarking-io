// The report page: masthead, controls, overview, one section per test
// category, run details and the colophon.
import { For, Show } from 'solid-js';
import { categoryId } from './components/common';
import { Controls, Masthead, type Section } from './components/Header';
import { Overview } from './components/Overview';
import { RunDetails } from './components/RunDetails';
import { TestCard } from './components/TestCard';
import type { CategoryModel, Model } from './model/generated';
import { thirdPartyNoticesId } from './shared/notices';
import { createReportState, ReportContext, useReport } from './state';

function CategorySection(props: { readonly category: CategoryModel }) {
  const report = useReport();
  const tests = () => props.category.tests.flatMap((id) => report.model.tests.filter((test) => test.id === id));
  return (
    <section class="category" id={categoryId(props.category.id)}>
      <div class="section-head">
        <h2>{props.category.title}</h2>
        <Show when={props.category.description}>
          <p>{props.category.description}</p>
        </Show>
      </div>
      <For each={tests()}>{(test) => <TestCard test={test} />}</For>
    </section>
  );
}

function Colophon() {
  const report = useReport();
  // The build inlines the licences of bundled packages into the page.
  const notices = document.getElementById(thirdPartyNoticesId)?.textContent ?? '';
  return (
    <footer class="colophon">
      <p>
        {report.model.tool}. Latencies are fio completion latencies (clat). Throughput uses decimal units: 1 MB/s = 10^6
        bytes per second.
      </p>
      <p>Charts drawn with Apache ECharts, licensed under the Apache License 2.0; interface built with Solid, MIT.</p>
      <Show when={notices}>
        <details class="data-view">
          <summary>Third-party licences</summary>
          <pre class="notices">{notices}</pre>
        </details>
      </Show>
    </footer>
  );
}

export function App(props: { readonly model: Model }) {
  // The model never changes after the page loads.
  const state = createReportState(props.model);
  const sections: Section[] = [
    { id: 'overview', title: 'Overview' },
    ...props.model.categories.map((category) => ({ id: categoryId(category.id), title: category.title })),
    { id: 'run-details', title: 'Run details' },
  ];
  return (
    <ReportContext value={state}>
      <Masthead />
      <Controls sections={sections} />
      <main id="report">
        <Overview />
        <For each={props.model.categories}>{(category) => <CategorySection category={category} />}</For>
        <RunDetails />
      </main>
      <Colophon />
    </ReportContext>
  );
}
