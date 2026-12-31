import { svg } from 'lit';

function icon(paths) {
  return svg`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${paths}</svg>`;
}

export var icons = {
  sidebar: icon(svg`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),
  menu: icon(svg`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),
  close: icon(svg`<path d="M6 6l12 12M18 6L6 18"/>`),
  filter: icon(svg`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),
  lock: icon(svg`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),
  search: icon(svg`<circle cx="10.5" cy="10.5" r="5.5"/><path d="M14.7 14.7L20 20"/>`),
  down: icon(svg`<path d="M6 9.5l6 6 6-6"/>`),
  check: icon(svg`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),
  less: icon(svg`<path d="M5.5 12h13"/>`),
  previous: icon(svg`<path d="M14.5 5l-7 7 7 7"/>`),
  next: icon(svg`<path d="M9.5 5l7 7-7 7"/>`),
  fluent: icon(svg`<path d="M5 4h14v6H5zM5 14h14v6H5z"/>`),
  paged: icon(svg`<path d="M5 4h14v16H5z"/>`),
  more: icon(svg`<path d="M5.5 12h13M12 5.5v13"/>`),
};
