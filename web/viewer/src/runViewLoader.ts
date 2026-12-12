// Loads the view of the open runs on demand. A page without runs needs
// neither the chart library nor the code that draws with it, so they
// stay out of the script that the page starts with.
import { lazy } from 'solid-js';

/**
 * The view of the open runs. Rendering it loads its module. Call
 * preload to start loading earlier, as soon as a run is on its way.
 */
export const LazyRunView = lazy(() => import('./RunView'), { export: 'RunView' });
