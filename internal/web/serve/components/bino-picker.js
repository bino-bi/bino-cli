import { LitElement, html, css, nothing } from 'lit';
import { live } from 'lit/directives/live.js';
import { styleMap } from 'lit/directives/style-map.js';
import { icons } from '../icons.js';

// For the component that has a picker: it draws into the tree of its parent, so
// that aria-describedby finds the texts there.
export var pickerStyles = css`
  .picker {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 36px;
    padding: 5px 10px 5px 12px;
    border: 1px solid var(--bino-shell-line);
    border-radius: 9px;
    line-height: 1.3;
    text-align: left;
  }
  .picker:hover, .picker[aria-expanded="true"] {
    border-color: var(--bino-shell-accent);
  }
  .picker span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
    color: var(--bino-shell-muted);
  }
  .picker i {
    font-style: normal;
  }
  .picker b {
    font-weight: 600;
    color: var(--bino-shell-text);
  }
  .popup {
    position: fixed;
    z-index: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    border: 1px solid var(--bino-shell-line);
    border-radius: 12px;
    background: var(--bino-shell-background);
    box-shadow: 0 12px 34px rgb(0 0 0 / 0.22);
    animation: grow 0.18s cubic-bezier(0.16, 1, 0.3, 1);
  }
  @keyframes grow {
    from { opacity: 0; transform: scale(0.9); }
  }
  .popup ul {
    flex: 1;
    min-height: 0;
    /* room for the focus ring */
    margin: 0 -4px;
    padding: 2px 4px;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  .popup label, .popup li button {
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
  .popup label:hover, .popup li button:hover {
    background: var(--bino-shell-soft);
  }
  .popup label span, .popup li button span {
    flex: 1;
    min-width: 0;
  }
  .popup li button[aria-pressed="true"] {
    font-weight: 600;
  }
  .popup input[type="checkbox"] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--bino-shell-accent);
  }
  .popup p {
    margin: 0;
    padding: 4px 8px;
    font-size: 13px;
    color: var(--bino-shell-muted);
  }
  @media (pointer: coarse) {
    .picker, .popup label, .popup li button {
      min-height: 44px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .popup {
      animation: none;
    }
  }
`;

/**
 * bino-picker: a button that opens a list with a search field. It sends pick
 * with a value of the list.
 */
class BinoPicker extends LitElement {
  static properties = {
    buttonId: { type: String },
    label: { type: String },
    required: { type: Boolean },
    text: { type: String }, // what the button says after the label
    items: { type: Array },
    values: { type: Array },
    multiple: { type: Boolean },
    describedBy: { type: String },
    texts: { type: Object },
    _open: { state: true },
    _search: { state: true },
    _place: { state: true },
  };

  constructor() {
    super();
    this._open = false;
    this._search = '';
    this._place = {};
    this._placePopup = this._placePopup.bind(this);
    this._onPointerdown = this._onPointerdown.bind(this);
  }

  createRenderRoot() {
    return this;
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    this.close();
  }

  render() {
    return html`
      <button type="button" class="picker" id=${this.buttonId} aria-haspopup="dialog" aria-expanded=${this._open ? 'true' : 'false'}
        aria-describedby=${this.describedBy || nothing} @click=${this._onToggle} @keydown=${this._onKeydown}>
        <span>${this.label}${this.required ? html`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${this.texts.required})</i>` : ''}: <b>${this.text}</b></span>${icons.down}
      </button>
      ${this._open ? this._renderPopup() : ''}
    `;
  }

  _found() {
    var search = this._search.trim().toLocaleLowerCase();
    return this.items.filter(function(item) { return item.label.toLocaleLowerCase().includes(search); });
  }

  _renderPopup() {
    var found = this._found();
    return html`
      <div class="popup" role="dialog" aria-label=${this.label} tabindex="-1" style=${styleMap(this._place)}
        @keydown=${this._onKeydown} @focusout=${this._onFocusout}>
        <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
          .value=${live(this._search)} @input=${(e) => { this._search = e.target.value; }}>
        <ul>${found.map(item => html`<li>${this._renderItem(item, this.values.includes(item.value))}</li>`)}</ul>
        ${found.length ? '' : html`<p role="status">${this.texts.nothingFound}</p>`}
      </div>`;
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
    if (!this.multiple) this.close(true);
  }

  async _onToggle() {
    if (this._open) {
      this.close(true);
      return;
    }
    this._search = '';
    this._placePopup();
    this._open = true;
    window.addEventListener('resize', this._placePopup);
    window.addEventListener('scroll', this._placePopup, true);
    document.addEventListener('pointerdown', this._onPointerdown, true);
    await this.updateComplete;
    // On a touch screen the focus in a field brings the keyboard up, over the list.
    this.querySelector(window.matchMedia('(pointer: coarse)').matches ? '.popup' : '.popup input')?.focus();
  }

  close(giveFocusBack) {
    if (!this._open) return;
    this._open = false;
    window.removeEventListener('resize', this._placePopup);
    window.removeEventListener('scroll', this._placePopup, true);
    document.removeEventListener('pointerdown', this._onPointerdown, true);
    if (giveFocusBack) this.querySelector('.picker').focus();
  }

  // Below the button, or above it when there is more room.
  _placePopup() {
    var box = this.querySelector('.picker').getBoundingClientRect();
    var gap = 6;
    var below = window.innerHeight - box.bottom - 2 * gap;
    var above = box.top - 2 * gap;
    var isBelow = below >= Math.min(300, above);
    var width = Math.max(box.width, 240);
    this._place = {
      width: width + 'px',
      left: Math.max(gap, Math.min(box.left, window.innerWidth - width - gap)) + 'px',
      maxHeight: Math.min(isBelow ? below : above, 360) + 'px',
      top: isBelow ? box.bottom + gap + 'px' : 'auto',
      bottom: isBelow ? 'auto' : window.innerHeight - box.top + gap + 'px',
      transformOrigin: isBelow ? '50% 0' : '50% 100%'
    };
  }

  _onPointerdown(e) {
    if (!e.composedPath().includes(this)) this.close();
  }

  _onFocusout(e) {
    if (e.relatedTarget && !this.contains(e.relatedTarget)) this.close();
  }

  _onKeydown(e) {
    if (!this._open) return;
    if (e.key === 'Escape') {
      e.stopPropagation(); // the sheet around it stays open
      this.close(true);
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      var stops = Array.from(this.querySelectorAll('.popup input, .popup li button'));
      var at = stops.indexOf(e.target);
      stops[Math.max(0, Math.min(at + (e.key === 'ArrowDown' ? 1 : -1), stops.length - 1))].focus();
    } else if (e.key === 'Enter' && e.target.type === 'search' && this._search.trim() && this._found().length) {
      e.preventDefault(); // else it also presses the button that gets the focus
      this._pick(this._found()[0]);
    }
  }
}

customElements.define('bino-picker', BinoPicker);
