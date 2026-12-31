import { LitElement, html, css, nothing } from 'lit';
import { live } from 'lit/directives/live.js';
import { onceClicked } from '../click.js';
import { icons } from '../icons.js';
import { describe, hasSliders, itemsOf, labelOf, maxOf, namesOf, positions, valuesOf, withChanges } from '../filter-state.js';
import { base } from './base.js';
import { pickerStyles } from './bino-picker.js';
import './bino-popup.js';

// More options, or longer ones, are a list with a search field.
var maxButtons = 6;
var maxButtonLength = 20;
var maxNames = 2; // of chosen values on a button, more are their number
var quietTime = 400; // ms without another change before the page loads
var ruler = document.createElement('canvas').getContext('2d');

/**
 * bino-filter: the control for one parameter of the route. It sends bino-change
 * with the new values as soon as the reader has set them, and bino-now when the
 * page does not have to wait for more of them. In a row it is a button
 * that shows the value and opens the control. bino-bad says if the reader left a
 * field that has no full value.
 */
class BinoFilter extends LitElement {
  static properties = {
    param: { type: Object },
    // values and max: what the page uses. refused: the answer of the server to
    // them. missing: the page needs a value. fixed: the reader cannot change it.
    // isSent: the values are in the address.
    state: { type: Object },
    epoch: { type: Number }, // a new one is a new page: what is typed goes away
    inRow: { type: Boolean, reflect: true, attribute: 'in-row' },
    inMenu: { type: Boolean }, // the popup around it closes with Escape
    messageEnd: { type: Function },
    texts: { type: Object },
    _halfTyped: { state: true }, // the reader left a field that has no full value
    _isOpen: { state: true }, // the popup
  };

  static styles = [base, pickerStyles, css`
    :host {
      display: block;
    }
    .label {
      display: flex;
      gap: 8px;
      align-items: baseline;
      margin-bottom: 6px;
      font-size: 13px;
      font-weight: 600;
    }
    .label > :first-child {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .label .side {
      flex: none;
      margin-left: auto;
      font-weight: 400;
      color: var(--bino-shell-muted);
    }
    .note {
      margin: 6px 0 0;
      font-size: 13px;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    .label + .note {
      margin: -2px 0 6px;
    }
    .note.error, .required {
      color: var(--bino-shell-error);
    }
    .locked {
      display: flex;
      gap: 8px;
      margin: 0;
      font-size: 14px;
      color: var(--bino-shell-muted);
    }
    .locked span {
      min-width: 0;
      overflow-wrap: anywhere;
    }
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
      display: flex;
      flex-direction: column;
      contain: inline-size; /* as wide as the button, however long an option is */
      min-width: 240px;
      --popup-padding: 10px;
      padding: var(--popup-padding);
    }
    :host([in-row]) .popup {
      min-width: 270px;
      --popup-padding: 14px;
    }
    @media not all and (pointer: coarse) {
      .label.touch {
        display: none;
      }
    }
    :host([in-row]) .popup > .link {
      align-self: start;
    }
    :host([in-row]) .picker {
      width: auto;
      white-space: nowrap;
    }
    /* The label is cut before the value is. */
    :host([in-row]) .picker > span {
      display: flex;
      max-width: 270px;
    }
    :host([in-row]) .picker span span, :host([in-row]) .picker b {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([in-row]) .picker b {
      flex: none;
      max-width: 170px;
      margin-left: 0.3em;
    }
    :host([in-row]) .picker.fixed {
      padding: 5px 2px;
      border-color: transparent;
    }
    :host([in-row]) .picker.fixed b {
      font-weight: 400;
      color: inherit;
    }
    :host([in-row]) .picker:hover, :host([in-row]) .picker[aria-expanded="true"] {
      border-color: var(--bino-shell-focus);
    }
    :host([in-row]) .picker.error {
      border-color: var(--bino-shell-error);
    }
    .pills {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
    }
    .pills button {
      max-width: 100%;
      min-height: 34px;
      padding: 0 12px;
      overflow-wrap: anywhere;
      border: 1px solid var(--bino-shell-line);
      border-radius: 99px;
      transition: background-color 0.12s, color 0.12s, transform 0.12s;
    }
    .pills button:hover {
      border-color: var(--bino-shell-muted);
    }
    .pills button:active {
      transform: scale(0.95);
    }
    .pills button[aria-pressed="true"] {
      border-color: var(--bino-shell-accent);
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: 1fr;
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
    }
    .segments button {
      position: relative;
      min-height: 32px;
      padding: 0 8px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .segments button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / var(--count));
      width: calc((100% - 4px) / var(--count));
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide), scale var(--bino-shell-glide);
    }
    @media (prefers-reduced-motion: no-preference) {
      .segments:not(:has(button ~ button ~ button)):active .marker { /* a switch with two states */
        scale: 0.94 0.84;
      }
    }
    .field {
      width: 100%;
      min-width: 0;
      min-height: 36px;
      padding: 0 10px;
      border: 1px solid var(--bino-shell-control);
      border-radius: 9px;
      background: var(--bino-shell-background);
    }
    .field[aria-invalid="true"] {
      border-color: var(--bino-shell-error);
    }
    .field::placeholder {
      color: var(--bino-shell-muted);
      opacity: 1;
    }
    .fields {
      display: flex;
      gap: 6px;
      align-items: center;
    }
    input[type="number"] {
      appearance: textfield;
    }
    input[type="number"]::-webkit-outer-spin-button,
    input[type="number"]::-webkit-inner-spin-button {
      appearance: none;
      margin: 0;
    }
    .fields .icon-button {
      width: 36px;
      height: 36px;
      border: 1px solid var(--bino-shell-control);
    }
    .sliders {
      position: relative;
      isolation: isolate;
      height: 28px;
    }
    .sliders::before, .sliders::after {
      content: '';
      position: absolute;
      top: 11px;
      height: 6px;
      border-radius: 3px;
      left: 0;
      right: 0;
      background: var(--bino-shell-line);
    }
    .sliders::after {
      left: var(--from);
      right: var(--rest);
      background: var(--bino-shell-accent);
    }
    .sliders input {
      position: absolute;
      z-index: 1;
      inset: 2px 0;
      width: 100%;
      height: 24px;
      margin: 0;
      appearance: none;
      background: transparent;
      pointer-events: none;
    }
    /* With both at the end only the first one can move. */
    .sliders input.above {
      z-index: 2;
    }
    .sliders input::-webkit-slider-thumb {
      appearance: none;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input::-moz-range-thumb {
      box-sizing: border-box;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input:focus-visible {
      outline: none;
    }
    .sliders input:focus-visible::-webkit-slider-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    .sliders input:focus-visible::-moz-range-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    @media (pointer: coarse) {
      .field {
        min-height: 44px;
        font-size: 16px; /* with a smaller one iOS zooms into the page */
      }
      .pills button, .segments button, .picker, :host([in-row]) .picker {
        min-height: 44px;
      }
      .fields .icon-button {
        width: 44px;
        height: 44px;
      }
      .label:has(~ bino-picker) { /* the search is an icon at its end */
        display: flex;
        align-items: center;
        min-height: 44px;
        padding-right: 52px;
      }
    }
  `];

  constructor() {
    super();
    this._typed = new Map(); // by the name of the field: not sent yet
    this._halfTyped = false;
    this._isOpen = false;
    this._isKeyDown = false; // a key that is held down changes the value about 30 times a second
  }

  willUpdate(changed) {
    if (!changed.has('epoch')) return;
    this._forgetTyped();
    this._close();
  }

  updated(changed) {
    if (!changed.has('_halfTyped') && !changed.has('param')) return;
    this.dispatchEvent(new CustomEvent('bino-bad', { detail: { name: this.param.name, isBad: this._halfTyped }, bubbles: true, composed: true }));
  }

  _forgetTyped() {
    this._typed.clear();
    this._halfTyped = false;
    // The value of a half typed number or date is '', so live() does not see it.
    this.renderRoot.querySelectorAll('input').forEach(function(input) {
      if (input.validity.badInput) input.value = '';
    });
  }

  _close() {
    this.renderRoot.querySelector('bino-popup')?.close();
  }

  render() {
    var { param, state, texts } = this;
    var id = 'param-' + param.name;
    var isTyping = this._typed.size > 0;
    var error = this._halfTyped ? texts.badValue
      : isTyping ? ''
      : state.refused ? state.refused.reason
      : !state.missing ? ''
      : param.type === 'select' ? texts.chooseValue : hasSliders(param) ? texts.chooseRange : texts.badValue;
    var describedBy = [param.description ? id + '-desc' : '', param.optionsFailed ? id + '-options' : '', error ? id + '-error' : '']
      .filter(Boolean).join(' ') || nothing;
    var control = { id: id, label: labelOf(param), describedBy: describedBy, invalid: !!error };
    var content = html`
      ${state.fixed ? this._renderLocked(control) : this._renderControl(control)}
      ${param.optionsFailed ? html`<p class="note error" id="${id}-options">${texts.optionsFailed}</p>` : ''}
      ${error ? html`<p class="note error" id="${id}-error">${error}</p>` : ''}
    `;
    if (!this.inRow) return content;
    return this._renderPopup({ ...control, id: id + '-button' }, state.missing ? texts.choose
      : state.values.length > maxNames ? String(state.values.length) : describe(param, state.values, state.max, texts), content);
  }

  // A button with the label and text. It opens a box with content.
  _renderPopup({ id, label, describedBy, invalid }, text, content) {
    var { param, state, texts } = this;
    var isRequired = param.required && !state.fixed;
    return html`
      <bino-popup .label=${label} .messageEnd=${this.messageEnd} @toggle=${(e) => { this._isOpen = e.target.open; }}>
        <button slot="button" type="button" class="picker ${state.fixed ? 'fixed' : ''} ${invalid || param.optionsFailed ? 'error' : ''}" id=${id} aria-describedby=${describedBy}
          title=${this.inRow ? label + ': ' + text : nothing}>
          ${state.fixed ? icons.lock : ''}<span><span>${label}</span>${isRequired ? html`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${texts.required})</i>` : ''}: <b>${text}</b>${
            state.fixed ? html`<i class="hidden-text"> (${texts.locked})</i>` : ''}</span>${icons.down}
        </button>
        <div class="popup">${content}</div>
      </bino-popup>`;
  }

  // forId: the field of the label, else a group of buttons takes its name from it.
  _renderLabel({ id, label }, side, forId) {
    var name = html`${label}${this.param.required && !this.state.fixed ? html`<span class="required" aria-hidden="true">*</span>` : ''}${
      // Fields say it with aria-required, a group of buttons cannot.
      this.param.required && !this.state.fixed && this.param.type === 'select' ? html`<span class="hidden-text"> (${this.texts.required})</span>` : ''}`;
    return html`
      <div class="label">
        ${forId ? html`<label for=${forId}>${name}</label>` : html`<span id="${id}-label">${name}</span>`}
        ${side ? html`<span class="side">${side}</span>` : ''}
      </div>
      ${this._renderDescription(id)}`;
  }

  _renderDescription(id) {
    return this.param.description ? html`<p class="note" id="${id}-desc">${this.param.description}</p>` : '';
  }

  _renderLocked(control) {
    var { param, state, texts } = this;
    return html`
      ${this._renderLabel(control)}
      <p class="locked" id=${control.id}>${icons.lock}<span>${describe(param, state.values, state.max, texts)} (${texts.locked})</span></p>`;
  }

  _renderControl(control) {
    var { param, state } = this;
    var options = param.options || {};
    switch (param.type) {
      case 'select':
        return this._renderSelect(control);
      case 'number_range':
        return hasSliders(param) ? this._renderSliders(control) : this._renderRange(control, options);
      case 'number':
        return html`
          ${this._renderLabel(control, '', control.id)}
          <div class="fields">
            ${this._renderStep(control, -1, options.min)}
            ${this._renderField(control, 'number', param.name, state.values[0], options)}
            ${this._renderStep(control, 1, options.max)}
          </div>`;
      default: {
        var type = param.type === 'date' ? 'date' : param.type === 'date_time' ? 'datetime-local' : 'text';
        return html`
          ${this._renderLabel(control, '', control.id)}
          ${this._renderField(control, type, param.name, state.values[0], options)}`;
      }
    }
  }

  _renderField(control, type, name, value, options) {
    // live: the reader changes the field too, and lit skips a value that it set before.
    return html`<input type=${type} class="field" id=${control.id} name=${name} aria-label=${control.name || nothing}
      .value=${live(this._typed.get(name) ?? (value || ''))}
      placeholder=${this.param.default ?? ''} min=${options.min ?? nothing} max=${options.max ?? nothing} step=${options.step ?? nothing}
      aria-required=${this.param.required && name === this.param.name ? 'true' : nothing} aria-invalid=${control.invalid ? 'true' : 'false'}
      aria-describedby=${control.describedBy} autocomplete="off"
      @input=${this._onType} @change=${({ target }) => onceClicked(() => this._send(target, false, this._keyWait()))} @blur=${this._onBlur}
      @keydown=${this._onKeydown} @keyup=${this._onKeyup}>`;
  }

  // The arrow keys in the field do the same.
  _renderStep({ label }, direction, end) {
    var { param, state, texts } = this;
    var value = parseFloat(this._typed.get(param.name) ?? state.values[0]);
    return html`<button type="button" class="icon-button" tabindex="-1" aria-label="${label}: ${direction < 0 ? texts.less : texts.more}"
      aria-disabled=${end !== undefined && value * direction >= end * direction ? 'true' : 'false'} @click=${() => this._onStep(direction)}>
      ${direction < 0 ? icons.less : icons.more}</button>`;
  }

  _renderRange(control, options) {
    var { param, state, texts } = this;
    // The server names the refused end, or both as "5 to 3".
    var badMax = control.invalid && !!state.refused && state.refused.value !== state.values[0];
    var badMin = control.invalid && !(badMax && state.refused.value === state.max);
    var end = (id, name, invalid) => ({ ...control, id: id, name: control.label + ' ' + name, invalid: invalid });
    return html`
      ${this._renderLabel(control, '', control.id)}
      <div class="fields">
        ${this._renderField(end(control.id, texts.minimum, badMin), 'number', param.name, state.values[0], options)}
        <span>${texts.to}</span>
        ${this._renderField(end(control.id + '-max', texts.maximum, badMax), 'number', param.name + '_max', state.max, options)}
      </div>`;
  }

  _renderSliders(control) {
    var { param, state, texts } = this;
    var { min, max, step } = param.options;
    var [from, to] = positions(param, this._typed.get(param.name) ?? state.values[0], this._typed.get(param.name + '_max') ?? state.max);
    var part = value => (max > min ? (value - min) / (max - min) * 100 : 0);
    // lit sets in this order: a value before min and max is cut to the browser default of 0 to 100.
    var slider = (id, name, value, end, isAbove) => html`
      <input type="range" id=${id} name=${name} class=${isAbove ? 'above' : ''} aria-label="${control.label} ${end}"
        min=${min} max=${max} step=${step ?? 1} .value=${live(String(value))}
        aria-describedby=${control.describedBy} @input=${this._onSlide} @change=${this._onSlid} @blur=${this._onSlideBlur}
        @keydown=${this._onSlideKeydown} @keyup=${this._onKeyup}>`;
    return html`
      ${this._renderLabel(control, texts.number(String(from)) + ' ' + texts.to + ' ' + texts.number(String(to)), control.id)}
      <div class="sliders" style="--from: ${part(from)}%; --rest: ${100 - part(to)}%">
        ${slider(control.id, param.name, from, texts.minimum, part(from) > 50)}
        ${slider(control.id + '-max', param.name + '_max', to, texts.maximum, false)}
      </div>
      ${state.missing && !this._typed.size ? html`
        <button type="button" class="link" @click=${this._onFullRange}>${texts.fullRange}</button>` : ''}
      ${(this.inRow || this.inMenu) && state.isSent && !param.required ? html`
        <button type="button" class="link" @click=${this._onNoRange}>${texts.reset}</button>` : ''}`;
  }

  _renderSelect(control) {
    var { param, state, texts } = this;
    var items = itemsOf(param, state.values, texts);
    var isNone = !state.values.length;
    var none = param.required && !param.multiple ? texts.choose : describe(param, [], '', texts);
    var isChosen = item => (isNone ? item.value === '' : state.values.includes(item.value));
    if (items.length <= maxButtons && items.every(item => item.label.length <= maxButtonLength)) {
      // Equal parts of one row, when the widest text fits into its part.
      var inRow = !param.multiple && items.length > 1 && items.length * (this._widthOf(items) + 16) <= 232;
      var at = items.findIndex(isChosen);
      return html`
        ${this._renderLabel(control, isNone && at < 0 ? none : param.multiple ? texts.chosen(state.values.length) : '')}
        <div id=${control.id} class=${inRow ? 'segments' : 'pills'} role="group" aria-labelledby="${control.id}-label" aria-describedby=${control.describedBy}
          style="--count: ${items.length}; --at: ${at}">
          ${inRow && at >= 0 ? html`<span class="marker"></span>` : ''}
          ${items.map(item => html`<button type="button" value=${item.value} aria-pressed=${isChosen(item) ? 'true' : 'false'}
            @click=${() => this._onPick(item.value, true)}>${item.label}</button>`)}
        </div>`;
    }
    if (this._canBeNone() && !param.multiple && !items.some(item => item.value === '')) items.unshift({ value: '', label: texts.none });
    var list = this._isOpen ? html`
      <bino-picker .items=${items} .values=${isNone ? [''] : state.values} .multiple=${!!param.multiple} .texts=${texts}
        @pick=${(e) => this._onPick(e.detail)}></bino-picker>` : '';
    if (this.inRow) return html`${this._renderLabel(control, param.multiple ? isNone ? none : texts.chosen(state.values.length) : '')}${list}`;
    return html`
      ${this._renderDescription(control.id)}
      ${this._renderPopup(control, isNone ? none : param.multiple ? String(state.values.length) : describe(param, state.values, '', texts), html`
        <div class="label touch" aria-hidden="true"><span>${control.label}</span></div>
        ${list}`)}`;
  }

  // The widest text of a chosen button, in px.
  _widthOf(items) {
    var { fontSize, fontFamily } = getComputedStyle(this);
    ruler.font = '600 ' + fontSize + ' ' + fontFamily;
    return Math.max(...items.map(item => ruler.measureText(item.label).width));
  }

  // Without a value the page has none, and not the default.
  _canBeNone() {
    return !this.param.required && !this.param.default;
  }

  _onPick(value, isButton) {
    var { param, state, texts } = this;
    var others = state.values.filter(other => other !== value);
    var isChosen = others.length < state.values.length;
    var values;
    if (param.multiple) {
      // In the order of the list, so that the same choice has one address.
      values = itemsOf(param, isChosen ? others : others.concat(value), texts).map(item => item.value)
        .filter(item => (item === value ? !isChosen : others.includes(item)));
    } else {
      this._close();
      if (isChosen && !(isButton && this._canBeNone())) return;
      values = isChosen || !value ? [] : [value];
    }
    // Nothing is chosen. Without an empty value in the address the default counts.
    if (!values.length && param.allowEmpty && (param.multiple || param.default)) values = [''];
    this._change({ [param.name]: values }, param.multiple ? quietTime : 0);
  }

  _onType(e) {
    this._typed.set(e.target.name, e.target.value);
    this._halfTyped = false;
    this.requestUpdate();
  }

  _keyWait() {
    return this._isKeyDown ? quietTime : 0;
  }

  _onKeyup() {
    this._isKeyDown = false;
  }

  _onBlur({ target }) {
    this._isKeyDown = false;
    onceClicked(() => this._send(target, true));
  }

  _onSlideKeydown(e) {
    this._isKeyDown = true;
    if (e.key === 'Enter') this._endWait();
  }

  _onSlideBlur() {
    this._isKeyDown = false;
    onceClicked(() => this._endWait());
  }

  // The reader is done with a value that is sent already.
  _endWait() {
    this.dispatchEvent(new CustomEvent('bino-now', { bubbles: true, composed: true }));
  }

  _onKeydown(e) {
    this._isKeyDown = e.key !== ' '; // it opens the calendar of a date, and that gets the keyup
    if (e.key === 'Enter' && !e.isComposing) {
      this._send(e.target, true);
      if (!this._isOpen || e.target.validity.badInput) return;
      e.preventDefault(); // else it also presses the button that gets the focus
      this._close();
    } else if (e.key === 'Escape' && (this._isOpen || this.inMenu)) {
      this._forgetTyped(); // else the field sends it when it loses the focus
      this.requestUpdate();
    }
  }

  // isDone: the reader pressed Enter or left the field. Before that a date can
  // be without its day, or in the year 2 on the way to 2026.
  _send(input, isDone, wait = 0) {
    var { name, value, type, validity } = input;
    if (!this._typed.has(name) && !validity.badInput) {
      if (isDone) this._endWait();
      return;
    }
    if (validity.badInput) {
      this._halfTyped = isDone;
      return;
    }
    if (!isDone && type.startsWith('date') && value && value < '1000') return;
    this._typed.delete(name);
    this.requestUpdate();
    value = value.trim();
    var shown = (name === this.param.name ? this.state.values[0] : this.state.max) || '';
    if (value !== shown) this._change({ [name]: value ? [value] : null }, wait);
  }

  _onStep(direction) {
    var input = this.renderRoot.getElementById('param-' + this.param.name);
    if (direction < 0) input.stepDown();
    else input.stepUp();
    this._typed.set(input.name, input.value);
    this._send(input, true, quietTime);
  }

  _onSlide(e) {
    var [min, max] = this.renderRoot.querySelectorAll('.sliders input');
    if (parseFloat(min.value) > parseFloat(max.value)) {
      if (e.target === min) min.value = max.value;
      else max.value = min.value;
    }
    this._typed.set(min.name, min.value);
    this._typed.set(max.name, max.value);
    this.requestUpdate();
  }

  // The sliders stand at the ends, so no move of them can choose the full range.
  _onFullRange() {
    this._onSlide({});
    this.renderRoot.querySelector('.sliders input').focus(); // the button goes away
    this._onSlid();
  }

  // The full range is a value too. In a sidebar the chip takes the range away.
  _onNoRange() {
    this.renderRoot.querySelector('.sliders input').focus(); // the button goes away
    this._change(Object.fromEntries(namesOf(this.param).map(name => [name, null])), 0);
  }

  _onSlid() {
    var changes = Object.fromEntries(Array.from(this._typed, ([name, value]) => [name, [value]]));
    this._typed.clear();
    this._change(changes, this._keyWait());
  }

  // wait: the reader may go on, so the page loads after this time in ms.
  _change(changes, wait) {
    // What the page has with this change. The shell gives it to the filter again,
    // but later than the next key, and not at all when the address stays the same.
    var { param, state } = this;
    var query = withChanges(namesOf(param), '', changes);
    this.state = {
      ...state,
      values: param.name in changes ? valuesOf(param, query) : state.values,
      max: param.name + '_max' in changes ? maxOf(param, query) : state.max,
      isSent: !!query,
      refused: null
    };
    this.dispatchEvent(new CustomEvent('bino-change', { detail: { changes: changes, wait: wait }, bubbles: true, composed: true }));
  }
}

customElements.define('bino-filter', BinoFilter);
