// What the viewer is and where it comes from.
import { createEffect } from 'solid-js';
import { PageHeader } from '../components/Header';

const projectAddress = 'https://github.com/pkgshed/diskbench';

export function About() {
  createEffect(
    () => 'About the disk benchmark viewer',
    (title) => {
      document.title = title;
    },
  );
  return (
    <>
      <PageHeader title="About" subtitle="The viewer page of diskbench." />
      <main id="about">
        <section class="category">
          <div class="card prose">
            <h2>The viewer</h2>
            <p>
              This page shows the run archives that <code>diskbench run</code> writes. It reads an archive in your
              browser, and it sends nothing anywhere: the server that it comes from accepts no data, and the page may
              open no connection.
            </p>
            <p>
              diskbench runs a suite of fio benchmarks against a disk. Its source and its documentation are at{' '}
              <a href={projectAddress} rel="noreferrer">
                {projectAddress}
              </a>
              .
            </p>
          </div>
        </section>
      </main>
    </>
  );
}
