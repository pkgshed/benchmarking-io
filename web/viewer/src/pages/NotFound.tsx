// The page for an address that names no page.
import { createEffect } from 'solid-js';
import { PageHeader } from '../components/Header';
import { viewerPath } from '../routes';

export function NotFound() {
  createEffect(
    () => 'Page not found',
    (title) => {
      document.title = title;
    },
  );
  return (
    <>
      <PageHeader title="Page not found" subtitle="This address names no page of the viewer." />
      <main id="not-found">
        <section class="category">
          <div class="card prose">
            <p>
              <a href={viewerPath}>Go to the viewer</a>, where you open run archives.
            </p>
          </div>
        </section>
      </main>
    </>
  );
}
