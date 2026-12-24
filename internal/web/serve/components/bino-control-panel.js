import { LitElement, html, css, nothing } from 'lit';
import { live } from 'lit/directives/live.js';

var errorText = 'Enter a valid value.';

class BinoControlPanel extends LitElement {
  static properties = {
    routes: { type: Object },
    queryParams: { type: Array },
    missingParams: { type: Array },
    currentPath: { type: String, attribute: 'current-path' },
    mode: { type: String, reflect: true },
    open: { type: Boolean, reflect: true },
    _loading: { state: true },
    // Names of params shown in the error state: the server's missing params
    // until the user edits them, plus required params left empty on Apply.
    _errors: { state: true },
    // Server missing params the user has not edited yet; they keep the group highlight.
    _serverMissing: { state: true },
  };

  static styles = css`
    :host {
      width: var(--bino-sidebar-width);
      min-width: var(--bino-sidebar-width);
      background: var(--bino-surface);
      border-right: 1px solid var(--bino-border);
      padding: var(--bino-space-md);
      /* clear the shell's floating sidebar toggle */
      padding-top: calc(44px + var(--bino-space-md) + env(safe-area-inset-top, 0px));
      padding-left: calc(var(--bino-space-md) + env(safe-area-inset-left, 0px));
      padding-bottom: calc(var(--bino-space-md) + env(safe-area-inset-bottom, 0px));
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-md);
      overflow-y: auto;
      overscroll-behavior: contain;
      height: 100%;
      font-family: var(--bino-font-sans);
      transition: width var(--bino-transition-normal),
        min-width var(--bino-transition-normal),
        transform var(--bino-transition-normal);
    }
    :host([mode="pinned"]:not([open])) {
      width: 0;
      min-width: 0;
      padding-left: 0;
      padding-right: 0;
      border-right: none;
      overflow: hidden;
    }
    :host([mode="drawer"]) {
      position: fixed;
      top: 0;
      bottom: 0;
      left: 0;
      box-sizing: border-box;
      width: min(320px, 85vw);
      min-width: 0;
      height: auto;
      z-index: var(--bino-z-dropdown);
      transform: translateX(-100%);
    }
    :host([mode="drawer"][open]) {
      transform: translateX(0);
      box-shadow: var(--bino-shadow-page);
    }
    :host([hidden]) {
      display: none;
    }
    h3 {
      margin: 0;
      font-size: var(--bino-font-size-sm);
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: var(--bino-primary);
    }
    .sitemap {
      border-bottom: 1px solid var(--bino-border);
      padding-bottom: var(--bino-space-md);
      margin-bottom: var(--bino-space-sm);
    }
    .route-list {
      list-style: none;
      margin: var(--bino-space-sm) 0 0 0;
      padding: 0;
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-xs);
    }
    .route-list li a {
      display: flex;
      align-items: center;
      min-height: 44px;
      padding: var(--bino-space-sm) 0.75rem;
      border-radius: var(--bino-radius);
      text-decoration: none;
      color: var(--bino-text-muted);
      font-size: var(--bino-font-size-md);
      transition: background var(--bino-transition-fast);
      -webkit-tap-highlight-color: transparent;
    }
    .route-list li a:hover {
      background: var(--bino-surface-hover);
    }
    .route-list li.active a {
      background: var(--bino-surface-active);
      color: var(--bino-active-text);
      font-weight: 500;
    }
    .param-group {
      display: flex;
      flex-direction: column;
      gap: 0.375rem;
    }
    .param-group.missing {
      background: var(--bino-error-bg);
      border: 1px solid var(--bino-error-border);
      border-radius: var(--bino-radius);
      padding: 0.75rem;
      margin: -0.25rem;
    }
    .param-group.missing .param-label {
      color: var(--bino-error);
    }
    .param-label {
      font-size: var(--bino-font-size-base);
      font-weight: 500;
      color: var(--bino-text-muted);
    }
    .param-label .required {
      color: var(--bino-error);
      margin-left: 2px;
    }
    .param-desc {
      font-size: var(--bino-font-size-sm);
      color: var(--bino-text-secondary);
      margin: 0;
    }
    .param-options-failed,
    .param-error {
      color: var(--bino-error);
    }
    .param-input {
      padding: var(--bino-space-sm) 0.75rem;
      border: 1px solid var(--bino-border-light);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-family: inherit;
      transition: border-color var(--bino-transition-fast), box-shadow var(--bino-transition-fast);
    }
    .param-input:focus {
      outline: none;
      border-color: var(--bino-primary);
      box-shadow: 0 0 0 3px var(--bino-primary-ring);
    }
    .param-input.invalid {
      border-color: var(--bino-error);
    }
    .param-select {
      appearance: none;
      background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12'%3E%3Cpath fill='%236b777d' d='M3 5l3 3 3-3'/%3E%3C/svg%3E");
      background-repeat: no-repeat;
      background-position: right 0.75rem center;
      padding-right: 2rem;
      cursor: pointer;
    }
    .range-slider-container {
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-sm);
    }
    .range-values {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: var(--bino-font-size-base);
      color: var(--bino-text-muted);
      font-weight: 500;
    }
    .range-value {
      background: var(--bino-surface-hover);
      padding: var(--bino-space-xs) var(--bino-space-sm);
      border-radius: 4px;
      min-width: 3rem;
      text-align: center;
    }
    .range-sep {
      color: var(--bino-text-secondary);
      font-size: var(--bino-font-size-md);
    }
    .dual-range {
      position: relative;
      height: 1.5rem;
    }
    .range-slider {
      position: absolute;
      width: 100%;
      height: 6px;
      top: 50%;
      transform: translateY(-50%);
      -webkit-appearance: none;
      appearance: none;
      background: transparent;
      pointer-events: none;
      padding: 0;
      border: none;
      margin: 0;
    }
    .range-min { z-index: 1; }
    .range-max { z-index: 2; }
    .range-slider::-webkit-slider-runnable-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-webkit-slider-thumb {
      -webkit-appearance: none;
      appearance: none;
      width: 18px;
      height: 18px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      margin-top: -6px;
      box-shadow: var(--bino-shadow-header);
    }
    .range-slider::-moz-range-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-moz-range-thumb {
      width: 14px;
      height: 14px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      box-shadow: var(--bino-shadow-header);
    }
    input[type="date"].param-input,
    input[type="datetime-local"].param-input {
      cursor: pointer;
    }
    input[type="number"].param-input {
      -moz-appearance: textfield;
    }
    input[type="number"].param-input::-webkit-outer-spin-button,
    input[type="number"].param-input::-webkit-inner-spin-button {
      -webkit-appearance: none;
      margin: 0;
    }
    .apply-btn {
      padding: 0.625rem var(--bino-space-md);
      background: var(--bino-accent);
      color: var(--bino-on-accent);
      border: 1px solid var(--bino-accent-strong);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-weight: 500;
      cursor: pointer;
      transition: background var(--bino-transition-fast);
    }
    .apply-btn:hover {
      background: var(--bino-accent-strong);
    }
    .apply-btn:disabled {
      background: var(--bino-gray-400);
      border-color: var(--bino-gray-400);
      cursor: not-allowed;
    }
    @media (pointer: coarse) {
      .param-input,
      .param-select {
        /* 16px prevents the iOS focus auto-zoom */
        font-size: 16px;
        min-height: 44px;
      }
      .apply-btn {
        min-height: 44px;
      }
      .range-slider::-webkit-slider-thumb {
        width: 24px;
        height: 24px;
        margin-top: -9px;
      }
      .range-slider::-moz-range-thumb {
        width: 20px;
        height: 20px;
      }
    }
    @media print {
      :host {
        display: none !important;
      }
    }
  `;

  constructor() {
    super();
    this.routes = {};
    this.queryParams = [];
    this.missingParams = [];
    this.currentPath = '/';
    this.mode = 'pinned';
    this.open = true;
    this._loading = false;
    this._errors = new Set();
    this._serverMissing = new Set();
    // Picked select values that are not applied yet. The URL does not have them.
    this._picked = new Map();
    // The query of the page that is shown. Back changes the address before its page is loaded.
    this._query = '';
  }

  // inert must be gone before focusFirst moves focus in.
  focusFirst() {
    var self = this;
    this.updateComplete.then(function() {
      var el = self.renderRoot.querySelector('.route-list a, .param-input, .apply-btn');
      if (el) el.focus();
    });
  }

  willUpdate(changed) {
    // A closed panel is only moved or shrunk by CSS; inert takes it out of the tab order.
    if (changed.has('open')) this.inert = !this.open;
    if (changed.has('missingParams')) {
      this._errors = new Set(this.missingParams);
      this._serverMissing = new Set(this.missingParams);
    }
  }

  // Public methods for JS updates (used by serve-app.js)
  updateConfig(config) {
    if (config.routes !== undefined) this.routes = config.routes;
    if (config.queryParams !== undefined) this.queryParams = config.queryParams;
    if (config.missingParams !== undefined) this.missingParams = config.missingParams;
    if (config.currentPath !== undefined) this.currentPath = config.currentPath;
    this._picked = new Map();
    this._query = window.location.search;
  }

  setLoading(loading) {
    this._loading = loading;
  }

  render() {
    var routeKeys = Object.keys(this.routes).sort();
    var hasRoutes = routeKeys.length > 0;
    var hasParams = this.queryParams.length > 0;

    // Hide the panel when there is nothing to show
    this.hidden = !hasRoutes && !hasParams;

    var urlParams = new URLSearchParams(this._query);

    return html`
      ${hasRoutes ? this._renderNavigation(routeKeys) : ''}
      ${hasParams ? this._renderParams(urlParams) : ''}
    `;
  }

  _renderNavigation(routeKeys) {
    return html`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${routeKeys.map(path => {
            var title = this.routes[path] || path;
            var isActive = path === this.currentPath;
            return html`
              <li class=${isActive ? 'active' : ''}>
                <a href=${path} @click=${(e) => this._onRouteClick(e, path)}>${title}</a>
              </li>
            `;
          })}
        </ul>
      </div>
    `;
  }

  _renderParams(urlParams) {
    return html`
      <h3>Parameters</h3>
      ${this.queryParams.map(param => this._renderParamGroup(param, urlParams))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading ? 'Loading...' : 'Apply'}
      </button>
    `;
  }

  _renderParamGroup(param, urlParams) {
    var value = urlParams.get(param.name);
    var value2 = null;
    if (param.type === 'number_range') {
      value2 = urlParams.get(param.name + '_max');
    }
    if (value === null && param.default !== undefined && param.default !== null) {
      value = param.default;
    }
    value = value || '';
    value2 = value2 || '';
    var isMissing = this._errors.has(param.name);
    var fromServer = isMissing && this._serverMissing.has(param.name);
    var id = 'param-' + param.name;
    var describedBy = [
      param.description ? id + '-desc' : '',
      param.optionsFailed ? id + '-options' : '',
      isMissing ? id + '-error' : '',
    ].filter(Boolean).join(' ');

    return html`
      <div class="param-group ${fromServer ? 'missing' : ''}">
        <label class="param-label" for=${id}>
          ${param.name}${param.required ? html`<span class="required" aria-hidden="true">*</span>` : ''}
        </label>
        ${param.description ? html`<p class="param-desc" id="${id}-desc">${param.description}</p>` : ''}
        ${param.optionsFailed ? html`<p class="param-desc param-options-failed" id="${id}-options">Options could not be loaded.</p>` : ''}
        ${this._buildInput(param, value, value2, isMissing, describedBy)}
        <p class="param-desc param-error" id="${id}-error" ?hidden=${!isMissing}>${errorText}</p>
      </div>
    `;
  }

  _buildInput(param, value, value2, isMissing, describedBy) {
    var type = param.type || 'string';
    var opts = param.options || {};
    var invalidClass = isMissing ? ' invalid' : '';
    var id = 'param-' + param.name;
    var invalid = isMissing ? 'true' : 'false';
    var desc = describedBy || nothing;
    var required = param.required ? 'true' : nothing;

    switch (type) {
      case 'number':
        return html`<input type="number"
          class="param-input${invalidClass}" id=${id}
          name=${param.name} .value=${value}
          data-required=${param.required} data-param=${param.name}
          aria-required=${required} aria-invalid=${invalid} aria-describedby=${desc}
          placeholder=${param.default != null ? String(param.default) : ''}
          min=${opts.min ?? ''} max=${opts.max ?? ''} step=${opts.step ?? ''}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;

      case 'number_range': {
        var minVal = opts.min !== undefined ? opts.min : 0;
        var maxVal = opts.max !== undefined ? opts.max : 100;
        var stepVal = opts.step !== undefined ? opts.step : 1;
        var curMin = value !== '' ? parseFloat(value) : minVal;
        var curMax = value2 !== '' ? parseFloat(value2) : maxVal;
        // updateDisplay writes textContent, which would remove the node of a child expression.
        // lit sets in this order: a value before min and max is cut to the browser default of 0 to 100.
        return html`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value" id="range-min-${param.name}" .textContent=${String(curMin)}></span>
              <span class="range-sep">\u2013</span>
              <span class="range-value" id="range-max-${param.name}" .textContent=${String(curMax)}></span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${invalidClass}"
                id=${id} aria-label="${param.name} minimum"
                name=${param.name}
                min=${minVal} max=${maxVal} step=${stepVal} .value=${String(curMin)}
                data-required=${param.required} data-param=${param.name}
                aria-invalid=${invalid} aria-describedby=${desc}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${id}-max" aria-label="${param.name} maximum"
                name="${param.name}_max"
                min=${minVal} max=${maxVal} step=${stepVal} .value=${String(curMax)}
                data-required="false" data-param=${param.name}
                aria-describedby=${desc}
                @input=${this._onRangeInput}>
            </div>
          </div>`;
      }

      case 'select': {
        var items = opts.items || [];
        var listed = value === '' || items.some(item => item.value === value);
        var shown = this._picked.get(param.name) ?? value;
        // live: the browser changes the selected option too, and lit skips a value that it set before.
        return html`
          <select class="param-input param-select${invalidClass}" id=${id}
            name=${param.name} data-required=${param.required} data-param=${param.name}
            aria-required=${required} aria-invalid=${invalid} aria-describedby=${desc}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            ${!param.required ? html`<option value="" .selected=${live(shown === '')}>-- Select --</option>` : ''}
            ${!listed ? html`<option value=${value} .selected=${live(shown === value)}>${value} (not in the list)</option>` : ''}
            ${items.map(item => html`
              <option value=${item.value} .selected=${live(shown === item.value)}>
                ${item.label || item.value}
              </option>
            `)}
          </select>`;
      }

      case 'date':
        return html`<input type="date" class="param-input${invalidClass}" id=${id}
          name=${param.name} .value=${value}
          data-required=${param.required} data-param=${param.name}
          aria-required=${required} aria-invalid=${invalid} aria-describedby=${desc}
          placeholder=${param.default != null ? String(param.default) : ''}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;

      case 'date_time':
        return html`<input type="datetime-local" class="param-input${invalidClass}" id=${id}
          name=${param.name} .value=${value}
          data-required=${param.required} data-param=${param.name}
          aria-required=${required} aria-invalid=${invalid} aria-describedby=${desc}
          placeholder=${param.default != null ? String(param.default) : ''}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;

      case 'string':
      default:
        return html`<input type="text" class="param-input${invalidClass}" id=${id}
          name=${param.name} .value=${value}
          data-required=${param.required} data-param=${param.name}
          aria-required=${required} aria-invalid=${invalid} aria-describedby=${desc}
          placeholder=${param.default != null ? String(param.default) : ''}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;
    }
  }

  updated() {
    this._setupRangeSliders();
  }

  _setupRangeSliders() {
    var self = this;
    this.renderRoot.querySelectorAll('.dual-range').forEach(function(container) {
      var minSlider = container.querySelector('.range-min');
      var maxSlider = container.querySelector('.range-max');
      if (!minSlider || !maxSlider) return;

      // Only attach listeners once
      if (minSlider._rangeSetup) return;
      minSlider._rangeSetup = true;

      var minDisplay = self.renderRoot.getElementById('range-min-' + minSlider.name);
      var maxDisplay = self.renderRoot.getElementById('range-max-' + maxSlider.name);

      function updateDisplay() {
        var minVal = parseFloat(minSlider.value);
        var maxVal = parseFloat(maxSlider.value);
        if (minVal > maxVal) {
          if (this === minSlider) { minSlider.value = maxVal; minVal = maxVal; }
          else { maxSlider.value = minVal; maxVal = minVal; }
        }
        if (minDisplay) minDisplay.textContent = minSlider.value;
        if (maxDisplay) maxDisplay.textContent = maxSlider.value;
      }
      minSlider.addEventListener('input', updateDisplay);
      maxSlider.addEventListener('input', updateDisplay);
    });
  }

  _onRouteClick(e, path) {
    e.preventDefault();
    this.dispatchEvent(new CustomEvent('bino-navigate', {
      detail: { path: path },
      bubbles: true,
      composed: true
    }));
  }

  _onKeypress(e) {
    if (e.key === 'Enter') this._onApply();
  }

  _onInputChange(e) {
    var name = e.target.dataset.param;
    if (e.target.tagName === 'SELECT') this._picked.set(name, e.target.value);
    if (this._serverMissing.has(name)) {
      var server = new Set(this._serverMissing);
      server.delete(name);
      this._serverMissing = server;
    }
    if (this._errors.has(name)) {
      var errors = new Set(this._errors);
      errors.delete(name);
      this._errors = errors;
    }
  }

  _onRangeInput(e) {
    this._onInputChange(e);
  }

  _onApply() {
    var inputs = this.renderRoot.querySelectorAll('.param-input');
    var params = new URLSearchParams();
    var valid = true;
    var errors = new Set();

    inputs.forEach(function(input) {
      var name = input.name;
      var value = input.value.trim();
      var required = input.dataset.required === 'true';
      if (required && !value) {
        errors.add(input.dataset.param);
        valid = false;
      } else if (value) {
        params.set(name, value);
      }
    });
    this._errors = errors;

    if (!valid) return;

    this.dispatchEvent(new CustomEvent('bino-apply-params', {
      detail: { params: params },
      bubbles: true,
      composed: true
    }));
  }
}

customElements.define('bino-control-panel', BinoControlPanel);
