// Everything that shows runs: the overview, one section per test
// category, the conclusion, and the run details. It draws the charts, so the chart
// library comes with it. The page loads this module when its reader
// opens the first archive, see runViewLoader.ts.
import { For, onSettled, Show } from 'solid-js';
import { arriveAtAddress } from './address';
import { Overview } from './components/Overview';
import { Conclusion } from './components/Readings';
import { RunDetails } from './components/RunDetails';
import { TestCard } from './components/TestCard';
import type { CategoryModel } from './model/generated';
import { useReport } from './state';

function CategorySection(props: { readonly category: CategoryModel }) {
  const report = useReport();
  const tests = () => props.category.tests.flatMap((id) => report.model.tests.filter((test) => test.id === id));
  return (
    <section class="page-section" id={report.anchors.categories.get(props.category.id)}>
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

export function RunView() {
  const report = useReport();
  onSettled(() => arriveAtAddress(report.anchors.cards));
  return (
    <>
      <Overview />
      <For each={report.model.categories}>{(category) => <CategorySection category={category} />}</For>
      <Conclusion />
      <RunDetails />
    </>
  );
}
