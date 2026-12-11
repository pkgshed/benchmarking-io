import { render } from '@solidjs/web';
import './styles.css';
import { App } from './App';
import { loadPageData } from './model/data';

const root = document.getElementById('app');
if (!root) {
  throw new Error('report page lacks its #app element');
}

const data = await loadPageData();
root.replaceChildren();
render(() => <App data={data} />, root);
