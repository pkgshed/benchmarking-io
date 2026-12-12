// The pages of the viewer and their addresses. The viewer itself is part
// of the script that the page starts with. The other pages load when
// their address is opened.
import { createRouter } from '@solidjs/router';
import { lazy } from 'solid-js';
import { Viewer } from './pages/Viewer';
import { aboutPath, viewerPath } from './routes';

export const Router = createRouter({
  routes: [
    { path: viewerPath, component: Viewer },
    { path: aboutPath, component: lazy(() => import('./pages/About'), { export: 'About' }) },
    { path: '*unknown', component: lazy(() => import('./pages/NotFound'), { export: 'NotFound' }) },
  ],
});
