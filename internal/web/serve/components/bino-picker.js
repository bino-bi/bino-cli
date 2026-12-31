import { LitElement, html, css } from 'lit';
import { live } from 'lit/directives/live.js';
import { icons } from '../icons.js';

// For the component that has a picker: it draws into the tree of its parent, that
// also has the styles of a field.
export var pickerStyles = css`
  bino-picker {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 0;
  }
  bino-picker ul {
    flex: 1;
    min-height: 0;
    /* room for the focus ring */
    margin: 0 -4px;
    padding: 2px 4px;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  bino-picker label, bino-picker li button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 32px;
    padding: 4px 8px;
    border-radius: 7px;
    line-height: 1.3;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: pointer;
  }
  bino-picker label:hover, bino-picker li button:hover {
    background: var(--bino-shell-soft);
  }
  bino-picker label span, bino-picker li button span {
    flex: 1;
    min-width: 0;
  }
  bino-picker li button[aria-pressed="true"] {
    font-weight: 600;
  }
  bino-picker input[type="checkbox"] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--bino-shell-accent);
  }
  bino-picker p {
    margin: 0;
    padding: 4px 8px;
    font-size: 13px;
    color: var(--bino-shell-muted);
  }
  @media (pointer: coarse) {
    bino-picker label, bino-picker li button {
      min-height: 44px;
    }
  }
`;

/**
 * bino-picker: a list with a search field. It sends pick with a value of the
 * list. It is a new one each time that it opens, so the search starts empty.
 */
class BinoPicker extends LitElement {
  static properties = {
    items: { type: Array },
    values: { type: Array },
    multiple: { type: Boolean },
    texts: { type: Object },
    _search: { state: true },
  };

  constructor() {
    super();
    this._search = '';
    this.addEventListener('keydown', this._onKeydown);
  }

  createRenderRoot() {
    return this;
  }

  render() {
    var found = this._found();
    return html`
      <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
        .value=${live(this._search)} @input=${(e) => { this._search = e.target.value; }}>
      <ul>${found.map(item => html`<li>${this._renderItem(item, this.values.includes(item.value))}</li>`)}</ul>
      ${found.length ? '' : html`<p role="status">${this.texts.nothingFound}</p>`}
    `;
  }

  _found() {
    var search = this._search.trim().toLocaleLowerCase();
    return this.items.filter(function(item) { return item.label.toLocaleLowerCase().includes(search); });
  }

  _renderItem(item, isChosen) {
    if (this.multiple) {
      return html`<label><input type="checkbox" value=${item.value} .checked=${live(isChosen)} @change=${() => this._pick(item)}><span>${item.label}</span></label>`;
    }
    return html`<button type="button" value=${item.value} aria-pressed=${isChosen ? 'true' : 'false'} @click=${() => this._pick(item)}>
      <span>${item.label}</span>${isChosen ? icons.check : ''}</button>`;
  }

  _pick(item) {
    this.dispatchEvent(new CustomEvent('pick', { detail: item.value }));
  }

  _onKeydown(e) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      var stops = Array.from(this.querySelectorAll('input, li button'));
      var at = stops.indexOf(e.target);
      stops[Math.max(0, Math.min(at + (e.key === 'ArrowDown' ? 1 : -1), stops.length - 1))].focus();
    } else if (e.key === 'Enter' && e.target.type === 'search' && this._search.trim() && this._found().length) {
      e.preventDefault(); // else it also presses the button that gets the focus
      this._pick(this._found()[0]);
    }
  }
}

customElements.define('bino-picker', BinoPicker);
