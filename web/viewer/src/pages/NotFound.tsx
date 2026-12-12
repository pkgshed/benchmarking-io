// The page for an address that names no page.
import { createEffect } from 'solid-js';
import { PageTitle } from '../components/Header';
import { viewerPath } from '../routes';

export function NotFound() {
  createEffect(
    () => 'Page not found',
    (title) => {
      document.title = title;
    },
  );
  return (
    <div class="page-frame">
      <div class="panel">
        <main id="not-found" class="pb-10">
          <PageTitle title="Page not found" subtitle="This address names no page of the viewer." />
          <section class="page-section">
            <div class="card prose max-w-[960px]">
              <p>
                <a href={viewerPath}>Go to the viewer</a>, where you open run archives.
              </p>
            </div>
          </section>
        </main>
      </div>
    </div>
  );
}
