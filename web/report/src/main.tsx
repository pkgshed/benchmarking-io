import { render } from '@solidjs/web';
import './styles.css';
import { App } from './App';
import { loadModel } from './model/data';

const root = document.getElementById('app');
if (!root) {
  throw new Error('report page lacks its #app element');
}

const model = await loadModel();
document.title = model.title;
root.replaceChildren();
render(() => <App model={model} />, root);
