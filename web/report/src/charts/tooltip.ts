// Tooltip content built from DOM nodes. Run labels and test titles come
// from the data, so they go in as text, never as HTML.

export interface TooltipRow {
  readonly colour: string;
  readonly value: string;
  readonly label: string;
}

function element(tag: string, className: string, text?: string): HTMLElement {
  const node = document.createElement(tag);
  node.className = className;
  if (text !== undefined) {
    node.textContent = text;
  }
  return node;
}

/** The value leads, the run follows, keyed by a short stroke of its colour. */
export function tooltipBox(title: string, rows: readonly TooltipRow[]): HTMLElement {
  const box = element('div', 'tip');
  if (title) {
    box.append(element('div', 'tip-title', title));
  }
  for (const row of rows) {
    const line = element('div', 'tip-row');
    const key = element('span', 'line-key');
    key.style.background = row.colour;
    line.append(key, element('strong', '', row.value), element('span', 'tip-label', row.label));
    box.append(line);
  }
  return box;
}
