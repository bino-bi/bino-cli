import { LitElement, html, css, nothing, render } from 'lit';
import { styleMap } from 'lit/directives/style-map.js';
import { decodeBase64, waitForEngine } from '../shared/dom-utils.js';
import { createFitScaler } from './fit-scale.js';
import { focusedElement, mayFocus } from './focus.js';
import { whenQuiet } from './quiet.js';
import { hashOf, ReportPages } from './report-pages.js';
import { chipsOf, isMissing, labelOf, namesOf, pick, resetChanges, withChanges } from './filter-state.js';
import { icons } from './icons.js';
import { textsFor } from './texts.js';
import { base } from './components/base.js';
import './components/bino-chips.js';
import './components/bino-filters.js';
import './components/bino-markup.js';
import './components/bino-menu.js';
import './components/bino-pager.js';
import './components/bino-status.js';
import './components/bino-view-switch.js';

var config = window.__binoServeConfig || {};
var menu = config.menu || [];
var queryParams = config.queryParams || [];
var missingParams = config.missingParams || [];
var invalidParams = config.invalidParams || [];
var fixedParams = config.fixedParams || {};
var currentPath = config.currentPath || '/';
var currentURL = config.currentURL || '/';
var readAt = config.readAt;
var initialContextBase64 = config.initialContextBase64 || '';
var texts = textsFor(document.documentElement.lang);
// In the storage of the browser.
var foldedKey = 'bino-serve-folded';
var viewKey = 'bino-serve-view:' + config.id;
var canSwitchView = !!config.shell?.viewSwitch;
var largestScale = 1.7; // of a page in stage

// The steps of the keys in the paged view.
var stepsOfKey = {
  ArrowLeft: -1, ArrowUp: -1, PageUp: -1, Home: -Infinity,
  ArrowRight: 1, ArrowDown: 1, PageDown: 1, End: Infinity
};
// Where these keys and a swipe have their own work.
var fields = '#side, bino-popup[open], bino-filters, input, textarea, select, [contenteditable], [role="menu"], [role="listbox"], [role="slider"]';

// The address without a #place in the page.
function addressURL() {
  return window.location.pathname + window.location.search;
}

// The path of an address, encoded as the browser does it.
function pathOf(address) {
  return new URL(address, window.location.origin).pathname;
}

// The menu entry at a path.
function entryAt(path) {
  return menu.find(function(entry) { return pathOf(entry.path) === pathOf(path); });
}

function withQuery(path, query) {
  return query ? path + '?' + query : path;
}

function escapeHTML(text) {
  var element = document.createElement('p');
  element.textContent = text;
  return element.outerHTML;
}

function stored(key) {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function store(key, value) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // Without a storage it holds until the next page.
  }
}

function reportOf(contextBase64) {
  return new DOMParser().parseFromString(decodeBase64(contextBase64), 'text/html').querySelector('bn-context');
}

function isInField(e) {
  return e.composedPath().some(function(el) { return el.matches?.(fields); });
}

function sleep(ms) {
  return new Promise(function(resolve) { setTimeout(resolve, ms); });
}

// Waits for the updates of a component and of all parts in it. No click comes in between.
async function whenRendered(component) {
  await component.updateComplete;
  await Promise.all(Array.from(component.renderRoot.querySelectorAll('*'), function(part) { return part.updateComplete && whenRendered(part); }));
}

// Why a page could not be loaded, for the reader. help is what to do about it.
function loadError(reason, help, id) {
  return Object.assign(new Error(reason), { help: help, id: id });
}

async function request(url, signal) {
  try {
    var response = await fetch(url, { headers: { 'X-Requested-With': 'bino-serve' }, signal: signal });
    return { response: response, text: await response.text() };
  } catch {
    throw loadError(texts.noAnswer);
  }
}

// Puts the data of --data-mode url into the report. The engine asks for it only
// when it draws, so the report would look ready before its numbers are there.
async function loadData(report, signal) {
  await Promise.all(Array.from(report.querySelectorAll('bn-dataset[src], bn-datasource[src]'), async function(el) {
    var answer = await request(el.getAttribute('src'), signal);
    if (!answer.response.ok) return; // the engine asks too and shows the error
    el.textContent = answer.text;
    el.removeAttribute('src');
  }));
}

/**
 * bino-serve-shell: what stands around a report, and the way from one report to
 * the next.
 *
 * The parts are components of their own. This one places them, from 1024px on as
 * the layout says: sidebar is a column with the menu and the filters, that folds
 * to a narrow bar. topbar is a row with the menu as tabs and a row with the
 * filters. stage is a dock below one large page, with the menu and the filters
 * behind buttons. Below that all are a sheet that opens over the report.
 * The document never scrolls - #outlet owns all report scrolling.
 */
class BinoServeShell extends LitElement {
  static properties = {
    narrow: { type: Boolean, reflect: true },
    topbar: { type: Boolean, reflect: true }, // the layout, and there is room for it
    stage: { type: Boolean, reflect: true }, // the same for this one
    folded: { type: Boolean, reflect: true },
    sheetOpen: { type: Boolean, reflect: true, attribute: 'sheet-open' },
    chromeless: { type: Boolean, reflect: true },
    // What the menu and the filters show. While a page loads it is that page.
    _path: { state: true },
    _query: { state: true },
    _epoch: { state: true }, // see bino-filter
    // What the reader sees while a page loads.
    _loading: { state: true },
    _busy: { state: true },
    _covered: { state: true }, // an empty page hides the report
    _loadingText: { state: true },
    _late: { state: true },
  };

  // Text color and font are only on the parts, not on the host: a report page
  // would inherit them.
  static styles = [base, css`
    :host {
      display: grid;
      grid: 'side bar' auto 'side content' minmax(0, 1fr) / 272px minmax(0, 1fr);
      width: 100%;
      height: 100%;
      background: var(--bino-shell-canvas);
      transition: grid-template-columns var(--bino-shell-glide);
    }
    :host([folded]) {
      grid-template-columns: 64px minmax(0, 1fr);
    }
    :host([narrow]) {
      grid: 'bar' auto 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([topbar]) {
      grid: 'top' auto 'content' minmax(0, 1fr) 'foot' auto / minmax(0, 1fr);
    }
    :host([chromeless]) {
      grid: 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([stage]) {
      grid: 'content' minmax(0, 1fr) 'dock' auto / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar, #top, #foot) {
      display: none;
    }
    #side, #bar, #top, #foot, #dock, #pager, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar, #top, #foot, #dock, #pager {
      color: var(--bino-shell-text);
      color-scheme: var(--bino-shell-scheme);
      background: var(--bino-shell-background);
    }
    #side {
      grid-area: side;
      position: relative;
      z-index: 2;
      display: flex;
      flex-direction: column;
      overflow: hidden auto;
      border-right: 1px solid var(--bino-shell-line);
      padding-left: env(safe-area-inset-left, 0px);
    }
    #head {
      display: flex;
      gap: 8px;
      align-items: center;
      flex: none;
      padding: calc(14px + env(safe-area-inset-top, 0px)) 8px 14px 16px;
    }
    #head bino-markup {
      flex: 1;
      min-width: 0;
    }
    #middle {
      position: relative; /* a hidden text in a filter scrolls with it */
      flex: 1;
      min-height: 160px;
      overflow: hidden auto;
      overscroll-behavior: contain;
      scrollbar-width: thin;
    }
    :is(#middle, .menu) > * {
      padding: 14px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #read-at {
      margin: 0;
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #side #footer {
      flex: none;
      padding: 14px 16px calc(14px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
    }
    :host([folded]) #head, :host([folded]) #middle > * {
      padding-left: 12px;
      padding-right: 12px;
    }
    :host([folded]) #fold {
      width: 40px;
    }
    #top {
      grid-area: top;
      z-index: 13; /* its menus open over the report and over a message */
      min-width: 0;
      border-bottom: 1px solid var(--bino-shell-line);
      padding: env(safe-area-inset-top, 0px) env(safe-area-inset-right, 0px) 0 env(safe-area-inset-left, 0px);
    }
    #routes {
      display: flex;
      gap: 10px 16px;
      align-items: center;
      min-height: 52px;
      padding: 8px 16px;
    }
    #routes bino-markup {
      flex: none;
      max-width: 35%;
    }
    #routes bino-menu {
      flex: 1;
      min-width: 0;
    }
    #routes #view {
      flex: none;
    }
    #top bino-filters {
      max-height: 40vh;
      overflow: hidden auto;
      padding: 8px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #foot {
      grid-area: foot;
      display: flex;
      gap: 4px 24px;
      align-items: center;
      padding: 9px 20px calc(9px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #foot bino-markup {
      flex: 1;
      min-width: 0;
    }
    #foot #read-at {
      flex: none;
      margin-left: auto;
    }
    /* In a row of its own, so that it never covers the page or a message. */
    #dock {
      grid-area: dock;
      justify-self: center;
      z-index: 13; /* its menus open over the report and over a message */
      display: flex;
      gap: 4px;
      align-items: center;
      max-width: calc(100% - 20px);
      margin: 0 10px calc(18px + env(safe-area-inset-bottom, 0px));
      padding: 6px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
    }
    #dock > * {
      flex: none;
    }
    #dock > #open-menu {
      flex: 0 1 auto;
      min-width: 0;
      max-width: 340px;
    }
    #dock .button {
      display: flex;
      gap: 8px;
      align-items: center;
      max-width: 100%;
      min-height: 44px;
      padding: 0 13px;
      border: 1px solid transparent;
      border-radius: 11px;
      font-weight: 600;
      white-space: nowrap;
    }
    #dock .button:is(:hover, [aria-expanded="true"]) {
      background: var(--bino-shell-soft);
    }
    #dock .button.error {
      border-color: var(--bino-shell-error);
    }
    #dock .required {
      margin-left: -5px;
      color: var(--bino-shell-error);
    }
    #dock .button .title {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    #dock .button .spinner {
      width: 18px;
      height: 18px;
    }
    #dock .count {
      padding: 1px 7px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 12px;
    }
    #dock .line {
      width: 1px;
      height: 26px;
      margin: 0 4px;
      background: var(--bino-shell-line);
    }
    :host([chromeless]) #dock .line {
      display: none;
    }
    .menu > :first-child {
      border-top: 0;
    }
    #open-filters {
      position: relative;
    }
    #open-filters button {
      position: relative;
      width: 40px;
    }
    #open-filters .count {
      position: absolute;
      top: 1px;
      right: 0;
      min-width: 16px;
      padding: 0 4px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 11px;
      line-height: 16px;
      text-align: center;
    }
    #bar {
      grid-area: bar;
      z-index: 1;
      display: flex;
      gap: 6px 10px;
      align-items: center;
      min-height: 52px;
      padding: calc(8px + env(safe-area-inset-top, 0px)) 16px 8px;
      border-bottom: 1px solid var(--bino-shell-line);
    }
    h1 {
      flex: none;
      max-width: 50%;
      margin: 0;
      overflow: hidden;
      font-size: 17px;
      line-height: 1.3;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    :host(:not([narrow])) h1:has(~ #view) {
      max-width: 40%;
    }
    h1:focus-visible {
      outline-offset: -2px;
    }
    #content {
      grid-area: content;
      min-width: 0;
      position: relative;
      isolation: isolate;
    }
    #outlet {
      position: relative;
      height: 100%;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    :host([stage]) #outlet:not(.paged) {
      height: calc(100% - 16px); /* serve.css has this distance to the dock for .paged, a page casts a shadow there */
    }
    #outlet:focus-visible {
      outline-color: var(--bino-shell-on-canvas);
      outline-offset: -2px;
    }
    @media screen {
      #outlet.paged { /* a message and the report share the height */
        display: flex;
        flex-direction: column;
      }
    }
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-shell-canvas);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-normal);
      transition-timing-function: ease-out;
    }
    #frame > div {
      position: absolute;
      background: var(--bino-surface);
      box-shadow: 0 10px 28px rgb(17 22 26 / 0.16);
    }
    :host([stage]) #frame > div {
      box-shadow: 0 4px 16px rgb(17 22 26 / 0.16); /* the one of a page in serve.css */
    }
    #progress {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      overflow: hidden;
    }
    #progress::before {
      content: '';
      display: block;
      width: 38%;
      height: 100%;
      border-radius: 3px;
      background: var(--bino-shell-on-canvas);
      animation: progress 1s ease-in-out infinite;
    }
    @keyframes progress {
      from { transform: translateX(-100%); }
      to { transform: translateX(270%); }
    }
    @media (prefers-reduced-motion: reduce) {
      #progress::before {
        width: 100%;
        animation: none;
      }
    }
    #content > #pager {
      position: absolute;
      bottom: calc(14px + env(safe-area-inset-bottom, 0px));
      left: 50%;
      z-index: 10;
      padding: 4px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 14px;
      box-shadow: 0 8px 26px rgb(0 0 0 / 0.2);
      transform: translateX(-50%);
    }
    #content:has(~ #foot) #pager {
      bottom: 14px; /* the footer keeps the distance to the edge of the screen */
    }
    #view {
      flex: 0 1000 auto; /* its texts go before a chip does */
      min-width: 84px;
      margin-left: auto;
    }
    :host([stage]) #view {
      flex: none;
      margin-left: 0;
    }
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
    }
    :host([stage]) bino-status[shown] {
      outline: 1px solid rgb(255 255 255 / 0.24); /* on a canvas that is as dark */
    }
    #scrim {
      position: fixed;
      inset: 0;
      z-index: 10;
      background: rgb(10 13 15 / 0.5);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    :host([narrow]) #side {
      position: fixed;
      inset: 0 auto 0 0;
      z-index: 11;
      width: min(300px, 86%);
      visibility: hidden;
      transform: translateX(-102%);
      transition: transform var(--bino-shell-glide), visibility var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #side {
      visibility: visible;
      transform: none;
      transition-property: transform; /* else it cannot take the focus yet */
    }
    /* The sheet covers the place above. */
    :host([narrow][sheet-open]) bino-status {
      place-self: end center;
      margin-bottom: calc(16px + env(safe-area-inset-bottom, 0px));
    }
    :host([narrow]) #bar {
      flex-wrap: wrap;
      padding-left: calc(8px + env(safe-area-inset-left, 0px));
      padding-right: 12px;
    }
    :host([narrow]) h1 {
      flex: 1;
      max-width: none;
    }
    :host([narrow]) bino-chips:not([hidden]) {
      flex: 0 0 100%;
      padding-left: 4px;
    }
    @media print {
      #side,
      #bar,
      #top,
      #foot,
      #dock,
      #frame,
      #progress,
      #pager,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];

  constructor() {
    super();
    this._messageEnd = this._messageEnd.bind(this);
    this._mq = window.matchMedia('(min-width: 1024px)');
    this._syncMode();
    this.chromeless = false;
    this._path = currentPath;
    this._query = window.location.search;
    this._epoch = 0;
    this._badFilters = new Set(); // names of the filters with a value that is not complete
    this._loading = false;
    this._busy = false;
    this._covered = false;
    this._emptyPage = {}; // its position and size
    this._loadingText = '';
    this._late = false;
    this._timers = [];
    this._load = null; // the load that runs: its AbortController, its address, if it is a Back or Forward, the number of the entry at its start, and if Back takes it back
    this._next = null; // the report that waits hidden for its swap
    this._view = canSwitchView && /^(fluent|paged)$/.exec(stored(viewKey))?.[0] || config.shell?.view;
    this._pages = null; // the ReportPages of the report in view
    this._nextPages = null; // the ones of _next
  }

  render() {
    var entry = entryAt(this._path);
    var chips = chipsOf(queryParams, this._query, fixedParams, texts);
    var canReset = chips.some(function(chip) { return chip.changes; });
    var active = new Set(chips.map(function(chip) { return chip.param; })).size;
    var title = entry ? entry.title : texts.notFoundTitle;
    var isCovered = this.narrow && this.sheetOpen;
    var count = this._pages?.count || 0;
    var viewSwitch = canSwitchView && count > 1 ? html`
      <bino-view-switch id="view" .view=${this._view} .small=${this.narrow || this.stage} .texts=${texts}></bino-view-switch>` : '';
    var pager = this._pages?.paged && count > 1 ? html`
      <bino-pager id="pager" .at=${this._pages.at} .count=${count} .locked=${this._covered} .texts=${texts}></bino-pager>` : '';
    var header = config.shell?.header || escapeHTML(config.shell?.title || '');
    var footer = config.shell?.footer;
    var loadsRoute = this._loading && entry !== entryAt(currentPath);
    var filters = html`
      <bino-filters ?hidden=${this.folded || !queryParams.length} .row=${this.topbar} .params=${queryParams} .query=${this._query}
        .pageQuery=${new URL(this._shownURL || currentURL, window.location.origin).search} .invalid=${invalidParams} .fixed=${fixedParams}
        .canReset=${canReset} .inMenu=${this.stage} .messageEnd=${this.stage && this._messageEnd} .epoch=${this._epoch} .texts=${texts}></bino-filters>`;
    var data = html`
      <p id="read-at" ?hidden=${this.folded || !readAt}>${readAt ? html`${texts.readAt} <time datetime=${readAt}>${new Date(readAt).toLocaleString(texts.locale, { dateStyle: 'medium', timeStyle: 'short' })}</time>` : ''}</p>`;
    var isAnyMissing = queryParams.some((param) => !fixedParams[param.name] && isMissing(param, this._query));
    var problem = isAnyMissing || invalidParams.length || queryParams.some((param) => this._badFilters.has(param.name)) ? texts.badFilter
      : queryParams.some((param) => param.optionsFailed) ? texts.optionsFailed : '';
    var around = this.stage ? html`
      <h1 class="hidden-text" tabindex="-1">${title}</h1>
      <aside id="dock" aria-label=${texts.sidebar} ?hidden=${this.chromeless && count < 2}>
        <bino-popup id="open-menu" dock .messageEnd=${this._messageEnd} .label=${texts.menu} ?hidden=${this.chromeless}>
          <button slot="button" type="button" class="button" title=${title} aria-label="${texts.menu}: ${title}" aria-busy=${loadsRoute ? 'true' : nothing}>
            ${loadsRoute ? html`<span class="spinner"></span>` : icons.menu}<span class="title">${title}</span></button>
          <div class="menu">
            <bino-markup place="header" .markup=${header}></bino-markup>
            <bino-menu .entries=${menu} .current=${entry} .loading=${loadsRoute} .query=${this._query} .texts=${texts}></bino-menu>
            ${data}
            <bino-markup id="footer" ?hidden=${!footer} .markup=${footer}></bino-markup>
          </div>
        </bino-popup>
        ${queryParams.length ? html`
          <bino-popup id="filter-menu" dock .messageEnd=${this._messageEnd} .label=${texts.filters}>
            <button slot="button" type="button" class="button ${problem ? 'error' : ''}" aria-label=${texts.openFilters(active)} aria-describedby=${problem ? 'filter-problem' : nothing}>
              ${icons.filter}<span>${texts.filters}</span>${isAnyMissing ? html`<span class="required">*</span>` : ''}${active ? html`<span class="count">${active}</span>` : ''}</button>
            <div class="menu">${filters}</div>
          </bino-popup>
          <span id="filter-problem" hidden>${problem}</span>` : ''}
        ${pager ? html`<span class="line"></span>${pager}` : ''}
        ${viewSwitch ? html`<span class="line"></span>${viewSwitch}` : ''}
      </aside>` : this.topbar ? html`
      <header id="top">
        <h1 class="hidden-text" tabindex="-1">${title}</h1>
        <div id="routes">
          <bino-markup place="header" line .markup=${header}></bino-markup>
          <bino-menu tabs .entries=${menu} .current=${entry} .loading=${loadsRoute} .query=${this._query} .texts=${texts}></bino-menu>
          ${viewSwitch}
        </div>
        ${filters}
      </header>` : html`
      <aside id="side" aria-label=${texts.sidebar} role=${this.narrow ? 'dialog' : nothing} aria-modal=${this.narrow ? 'true' : nothing}
        ?inert=${this.narrow && !this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${header}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded ? 'false' : 'true'} title=${this.folded ? texts.unfold : texts.fold}
            aria-label=${this.folded ? texts.unfold : texts.fold} @click=${() => this._setFolded(!this.folded)}>${icons.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${texts.close} @click=${this._closeSheet}>${icons.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${menu} .current=${entry} .loading=${loadsRoute} .query=${this._query}
            .folded=${this.folded} .texts=${texts}></bino-menu>
          ${filters}
          <div id="open-filters" ?hidden=${!this.folded || !queryParams.length}>
            <button type="button" class="icon-button" title=${texts.openFilters(0)} aria-label=${texts.openFilters(active)}
              @click=${this._openFilters}>${icons.filter}${active ? html`<span class="count">${active}</span>` : ''}</button>
          </div>
          ${data}
        </div>
        <bino-markup id="footer" ?hidden=${this.folded || !footer} .markup=${footer}></bino-markup>
      </aside>
      <header id="bar" ?inert=${isCovered}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen ? 'true' : 'false'} aria-label=${texts.openSheet} @click=${this._openSheet}>${icons.menu}</button>
        <h1 tabindex="-1">${title}</h1>
        ${this.narrow ? viewSwitch : ''}
        <bino-chips ?hidden=${!chips.length} .chips=${chips} .texts=${texts}></bino-chips>
        ${this.narrow ? '' : viewSwitch}
      </header>`;
    return html`
      ${around}
      <main id="content" ?inert=${isCovered}>
        <div id="outlet" aria-busy=${this._loading ? 'true' : 'false'} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered ? 'shown' : ''} aria-hidden="true"><div style=${styleMap(this._emptyPage)}></div></div>
        ${this._busy ? html`<div id="progress" aria-hidden="true"></div>` : ''}
        ${this.stage ? '' : pager}
      </main>
      ${this.topbar && (footer || readAt) ? html`
        <footer id="foot">
          <bino-markup id="footer" line ?hidden=${!footer} .markup=${footer}></bino-markup>
          ${data}
        </footer>` : ''}
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${texts}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `;
  }

  firstUpdated() {
    this._outlet = this.renderRoot.getElementById('outlet');
    this._fit = createFitScaler(this._outlet, () => this.stage ? largestScale : 1);
    this._notPrinted = document.createElement('div'); // how many pages a print would not have
    this._notPrinted.className = 'bino-not-printed';
    this.prepend(this._notPrinted);
    this._pageIsShown();

    this._mq.addEventListener('change', this._syncMode.bind(this));
    document.addEventListener('keydown', this._onKeydown.bind(this));
    this.addEventListener('bino-change', this._onChange.bind(this));
    this.addEventListener('bino-now', () => this._load?.endWait?.());
    this.addEventListener('bino-reset', this._onReset.bind(this));
    this.addEventListener('bino-bad', this._onBad.bind(this));
    this.addEventListener('bino-cancel', this._cancelLoad.bind(this));
    this.addEventListener('bino-turn', (e) => this._turn(e.detail));
    this.addEventListener('bino-view', (e) => this._setView(e.detail));
    this._outlet.addEventListener('touchstart', this._onTouchStart.bind(this), { passive: true });
    this._outlet.addEventListener('touchend', this._onTouchEnd.bind(this), { passive: true });

    // Handle initial content
    this._initContent();
  }

  // The controls get the data of the page, and the page is the one that a failed
  // load goes back to.
  _pageIsShown() {
    this._shownURL = addressURL();
    this._shownEntry = history.state;
    this._path = currentPath;
    this._query = window.location.search;
    this._loading = false;
    this.chromeless = !menu.length && !queryParams.length;
    this.requestUpdate();
  }

  _syncMode() {
    this.narrow = !this._mq.matches;
    this.sheetOpen = false;
    this.topbar = !this.narrow && config.shell?.layout === 'topbar';
    this.stage = !this.narrow && config.shell?.layout === 'stage';
    this.folded = !this.narrow && !this.topbar && !this.stage && !!stored(foldedKey);
    if (this._pages && this._pages.paged !== this._isPaged(this._pages)) this._layOut();
    this._drawWell();
  }

  // One page alone fills the stage too.
  _isPaged(pages) {
    return this._view === 'paged' && pages.count > (this.stage ? 0 : 1);
  }

  _setFolded(folded) {
    this.folded = folded;
    store(foldedKey, folded ? '1' : '');
  }

  async _openFilters() {
    this._setFolded(false);
    await this.updateComplete;
    this.renderRoot.getElementById('fold').focus();
  }

  async _openSheet() {
    this.sheetOpen = true;
    await this.updateComplete;
    this.renderRoot.getElementById('close').focus();
  }

  async _closeSheet() {
    if (!this.sheetOpen) return;
    this.sheetOpen = false;
    await this.updateComplete;
    this.renderRoot.getElementById('open-sheet').focus();
  }

  _onKeydown(e) {
    if (e.key === 'Escape') this._closeSheet();
    var steps = stepsOfKey[e.key];
    if (!steps || !this._pages?.paged || this.sheetOpen || e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || e.shiftKey || isInField(e)) return;
    e.preventDefault();
    this._turn(steps, e.repeat);
  }

  _onTouchStart(e) {
    var isSwipe = e.touches.length === 1 && !(window.visualViewport?.scale > 1.05) && !isInField(e);
    this._touch = isSwipe ? { x: e.touches[0].clientX, y: e.touches[0].clientY } : null;
  }

  _onTouchEnd(e) {
    if (!this._touch) return;
    var x = e.changedTouches[0].clientX - this._touch.x;
    var y = e.changedTouches[0].clientY - this._touch.y;
    this._touch = null;
    if (Math.abs(x) >= 50 && Math.abs(x) > 2 * Math.abs(y)) this._turn(x < 0 ? 1 : -1);
  }

  // Goes to another page of the report in the paged view. A key that is held down
  // makes only one entry in the history.
  _turn(steps, isRepeat) {
    var pages = this._pages;
    if (!pages?.paged || this._covered) return;
    var at = Math.max(0, Math.min(pages.count - 1, pages.at + steps));
    if (at === pages.at) return;
    pages.show(at);
    this.requestUpdate();
    if (this._load?.isBack) return; // the address is already the one of the other page
    var address = addressURL() + hashOf(at);
    if (isRepeat) {
      history.replaceState(history.state, '', address);
    } else {
      history.pushState(history.state + 1, '', address);
      this._shownEntry = history.state;
    }
  }

  _setView(view) {
    this._view = view;
    store(viewKey, view);
    this._layOut();
    this._drawWell();
  }

  // In a page with a scale the engine draws some charts and tables in another size,
  // and stage would make that large. Nothing makes the engine draw them well later,
  // so the report comes again. Without a new one it gets no larger than it is.
  _drawWell() {
    if (this.stage && this._pages?.paged && !this._load && this._pages.report.querySelector('.bino-scaled')) this._loadContent(this._shownURL, true, 0);
  }

  // Where the messages at the top of the content end, in px, and at least the
  // place of the one that says what loads.
  _messageEnd() {
    var messages = [this.renderRoot.querySelector('bino-status[shown]'), this.querySelector('.bino-missing-params-banner')];
    return Math.max(69, ...messages.map(function(message) { return message ? message.getBoundingClientRect().bottom : 0; }));
  }

  // Shows the reports in the view that counts now.
  _layOut() {
    this._nextPages?.setPaged(this._isPaged(this._nextPages));
    var pages = this._pages;
    if (this._isPaged(pages)) pages.at = pages.mostIn(this._outlet.getBoundingClientRect());
    pages.setPaged(this._isPaged(pages));
    this._showPages(pages);
    if (!pages.paged) this._scrollToPage(pages.at);
    this._syncAddress();
    pages.drawRest();
  }

  // Lays the report in view out as its pages want it. null: there is no report.
  _showPages(pages) {
    this._pages = pages;
    this._outlet.classList.toggle('paged', !!pages?.paged);
    this._fit.rebind();
    this._updateNotPrinted();
    this.requestUpdate();
  }

  // The browser prints when it wants, so this text is always up to date.
  _updateNotPrinted() {
    var missing = this._pages?.waiting;
    this._notPrinted.textContent = missing ? texts.notPrinted(missing, this._pages.count) : '';
  }

  // A copy of the address opens the page in view. The #place of a link stays.
  _syncAddress() {
    var pages = this._pages;
    if (!pages || this._view !== 'paged' || this._load?.isBack) return;
    var hash = window.location.hash;
    if (/^#page=/.test(hash) ? hash !== hashOf(pages.at) : pages.pageOf(hash) !== pages.at) {
      history.replaceState(history.state, '', addressURL() + hashOf(pages.at));
    }
  }

  _scrollToPage(at) {
    var page = this._pages.element(at);
    if (!page) return;
    var gap = parseFloat(getComputedStyle(this._pages.report).paddingTop);
    this._outlet.scrollTop += page.getBoundingClientRect().top - this._outlet.getBoundingClientRect().top - gap;
  }

  _initContent() {
    this._started = waitForEngine();
    if (config.error) {
      this._showPageError(config.error);
      return;
    }

    // If we have missing params, show the missing params message (no report to render)
    if (missingParams && missingParams.length > 0) {
      if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', this._showMissingParamsMessage.bind(this));
      } else {
        this._showMissingParamsMessage();
      }
      return;
    }

    // Wait for template engine to become ready, then inject initial content
    this._started = this._started.then(this._injectInitialContent.bind(this));
  }

  _injectInitialContent() {
    if (!initialContextBase64) return;
    var report = reportOf(initialContextBase64);
    initialContextBase64 = null;
    var hash = window.location.hash;
    var pages = this._takePages(report);
    pages.at = pages.pageOf(hash);
    pages.setPaged(this._isPaged(pages));
    this._shownReport().replaceWith(report);
    this._showPages(pages);
    if (!this._load) this._syncAddress();
    if (pages.paged) {
      pages.drawRest();
    } else if (hash) {
      whenQuiet(report).then(() => {
        if (pages === this._pages && !pages.paged && !this._outlet.scrollTop) this._scrollToPage(pages.at);
      });
    }
  }

  _takePages(report) {
    return new ReportPages(report, () => {
      this._updateNotPrinted();
      if (this.stage) this._fit.rebind(); // the page gets its size
    }, config.shell?.layout === 'stage');
  }

  // Shows a message in the content area, above the report when there is one.
  // text is a lit template: a value in it is text and never HTML.
  _addBanner(text) {
    // Create banner as light DOM child of the shell so it slots into the outlet
    var banner = document.createElement('div');
    banner.className = 'bino-missing-params-banner';
    banner.setAttribute('role', 'alert');
    render(html`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${text}</div>`, banner);
    this.prepend(banner);
    this._outlet.scrollTop = 0;
    return banner;
  }

  _removeBanners() {
    this.querySelectorAll('.bino-missing-params-banner').forEach(function(banner) { banner.remove(); });
  }

  // Removes the report and the messages.
  _clearPage() {
    this.querySelectorAll('bn-context').forEach(function(report) { report.remove(); });
    this._removeBanners();
    this._pages?.stop();
    this._showPages(null);
  }

  _showMissingParamsMessage() {
    this._clearPage();
    this._addBanner(html`
      <strong>${invalidParams.length ? texts.refusedTitle(invalidParams.length) : texts.missingTitle}</strong>
      ${invalidParams.map(function(invalid) {
        var param = queryParams.find(function(p) { return p.name === invalid.name; });
        return html`<p>${texts.refused(labelOf(param), invalid.value)} ${invalid.reason}</p>`;
      })}
      ${missingParams.length > invalidParams.length ? html`<p>${texts.fillIn[0]} <span class="required">*</span> ${texts.fillIn[1]}</p>` : ''}`);
  }

  // error is what the server says when it has no report for the address.
  _showPageError(error) {
    this._clearPage();
    this._addBanner(html`
      ${error.status === 404
        ? html`<strong>${texts.notFoundTitle}</strong><p>${texts.notFound} ${texts.chooseInMenu}</p>`
        : html`<strong>${texts.failedTitle}</strong><p>${texts.failed} ${texts.tryLater}</p>`}
      <p>${texts.errorID(error.id)}</p>`);
  }

  // The reader changed a filter.
  _onChange(e) {
    this._apply(e.detail.changes, e.detail.wait);
  }

  _onBad(e) {
    var { name, isBad } = e.detail;
    if (this._badFilters.has(name) === isBad) return;
    if (isBad) this._badFilters.add(name);
    else this._badFilters.delete(name);
    this.requestUpdate();
  }

  _onReset() {
    this._epoch++;
    this._apply(resetChanges(queryParams, fixedParams), 0);
  }

  async _apply(changes, wait) {
    var query = withChanges(queryParams.flatMap(namesOf), this._query, changes);
    var url = withQuery(currentPath, query);
    var hadFocus = document.activeElement !== document.body;
    if (this._path !== currentPath) {
      // Another route loads, and the filters are still the ones of the old route.
      // The reader stays on the way to the new one.
      this._query = query;
      var next = new URL(this._load.url, window.location.origin);
      var names = entryAt(this._path)?.params || [];
      query = withChanges(names, next.search, changes);
      if (query !== pick(next.search, names)) this._loadContent(withQuery(next.pathname, query), true, wait);
    } else if (queryParams.some(function(param) { return !fixedParams[param.name] && isMissing(param, query); })) {
      // The page needs one more value. It loads when the reader has set it.
      this._stopLoad();
      this._endFeedback();
      this._loading = false;
      this._path = currentPath;
      this._query = query;
    } else if (url === this._shownURL && !config.error) {
      if (this._load) this._cancelLoad(); // a tick that is taken back
      this._query = query;
    } else if (url !== this._load?.url) {
      this._loadContent(url, true, wait);
    }
    // The button that had the focus can be gone.
    await this.updateComplete;
    await Promise.all(Array.from(this.renderRoot.querySelectorAll('bino-chips, bino-filters'), function(part) { return part.updateComplete; }));
    if (hadFocus && document.activeElement === document.body) this._focusStart();
  }

  // A click on a link to a route. The filters come along when the route changes.
  _follow(entry, search, hash) {
    this._closeSheet();
    this.renderRoot.getElementById('open-menu')?.close();
    if (entry !== entryAt(currentPath)) {
      var own = new URLSearchParams(search);
      // The two ends of a range belong together.
      var ends = queryParams.map(namesOf).filter(function(names) { return own.has(names[0]) || own.has(names[1]); }).flat();
      var names = (entry.params || []).filter(function(name) { return !own.has(name) && !ends.includes(name); });
      search = [pick(this._query, names), own.toString()].filter(Boolean).join('&');
    }
    var url = withQuery(entry.path, search.replace(/^\?/, ''));
    if (hash && url === this._shownURL && !this._load && !config.error) {
      window.location.hash = hash;
    } else {
      this._navigateTo(url, hash);
    }
  }

  _navigateTo(url, hash) {
    this._loadContent(url, true, undefined, hash);
  }

  // push: add a history entry once the content is shown. Back/forward loads
  // pass false, since the browser has already moved the URL.
  // wait: only for a change of a filter, the time in ms in which the reader may
  // change it again.
  // hash: the #place of a link.
  async _loadContent(url, push, wait, hash = '') {
    if (!this._load) this._focused = focusedElement();
    // The latest click wins. The server stops the older request too.
    this._stopLoad();
    var stop = new AbortController();
    // With the address in view and a wait the shell draws the report again on its own.
    var isClick = push && (url !== this._shownURL || wait === undefined);
    this._load = { stop: stop, url: url, isBack: !push, entry: history.state, isClick: isClick };
    var samePath = pathOf(url) === pathOf(currentPath);
    this._showTarget(url, samePath);
    this._startFeedback(url, samePath);
    var self = this;
    // The page number stays when a filter changes.
    var place = function() { return hash || (samePath && self._pages?.paged ? hashOf(self._pages.at) : ''); };
    var pageIn = function(pages) { return pages.pageOf(push ? place() : window.location.hash); };
    try {
      if (wait) await Promise.race([sleep(wait), new Promise((resolve) => { this._load.endWait = resolve; })]);
      if (stop.signal.aborted) return;
      if (config.error) {
        // The head of an error page has no fonts and no scripts of the report.
        this._loadWhole(url, push, hash);
        return;
      }
      var page = await this._fetchPage(url, stop.signal, true);
      if (stop.signal.aborted) return;
      if (page.config.version !== config.version) {
        // The server has a new version, and this script and the engine are the old one.
        this._loadWhole(url, push, place());
        return;
      }
      if (page.report) {
        await loadData(page.report, stop.signal);
        await this._drawHidden(page.report, pageIn, stop.signal);
        if (stop.signal.aborted) return;
      }
    } catch (err) {
      if (stop.signal.aborted) return;
      console.error('bino: navigation failed', err);
      this._cancelLoad();
      this._showLoadError(err);
      // The message moves the report, and the empty page fades out in its place.
      this._fit.rebind();
      this._measurePage(true);
      return;
    }

    missingParams = page.config.missingParams || [];
    invalidParams = page.config.invalidParams || [];
    fixedParams = page.config.fixedParams || {};
    queryParams = page.config.queryParams || [];
    currentPath = page.config.currentPath || currentPath;
    readAt = page.config.readAt;
    document.documentElement.lang = page.language;
    texts = textsFor(page.language);
    if (page.report) {
      if (!this._shownReport()) this._closeSheet(); // the form is filled in
      hash = push ? place() : window.location.hash;
      this._swap(samePath && push);
      if (!this._pages.paged && hash) this._scrollToPage(this._pages.at);
    } else {
      hash = '';
      this._showMissingParamsMessage();
    }
    if (push && url !== addressURL()) {
      history.pushState(history.state + 1, '', url + hash);
    }
    // Not before pushState: the entry of the old page would get this title.
    document.title = page.title;
    this._load = null;
    this._syncAddress();
    if (wait === undefined || !samePath) this._epoch++; // the filters forget what was typed for the old page
    this._pageIsShown();
    if (this._covered) {
      // The filters of the new page can leave it another size. The empty page fades out in its place.
      await whenRendered(this);
      this._fit.rebind();
      this._measurePage(true);
    }
    this._endFeedback();
    this._restoreFocus();
    this._drawWell(); // the window can have another width now
  }

  // The browser loads the page. The feedback stays until it is there, and Cancel
  // or another click stops it.
  _loadWhole(url, push, hash) {
    var self = this;
    this._load.stop.signal.addEventListener('abort', function() { window.stop(); });
    // Back can bring this page back as it was left.
    window.addEventListener('pagehide', function() {
      self._load = null;
      self._giveUp();
    }, { once: true });
    // With the same address and a #place the browser would only look for the place.
    if (push && url !== addressURL()) window.location.assign(url + hash);
    else window.location.reload();
  }

  // The page at url. Throws when the answer is no page or an error page.
  async _fetchPage(url, signal, retry) {
    var { response, text } = await request(url, signal);
    var wait = response.headers.get('Retry-After');
    // A proxy says so while it starts the server.
    if (retry && response.status === 503 && wait && wait <= 30) {
      await sleep(wait * 1000);
      return this._fetchPage(url, signal, false);
    }
    if (response.status === 429) {
      throw loadError(texts.tooMany, wait > 0 ? texts.tryIn(wait) : texts.tryLater);
    }

    // Extract the config script data from the new page. The parameter form
    // and the error pages have one too. An answer of a proxy has none.
    var doc = new DOMParser().parseFromString(text, 'text/html');
    var configText = doc.getElementById('bino-serve-config')?.textContent || '';
    var configMatch = configText.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);
    if (!configMatch) {
      throw loadError(response.ok ? texts.noReportPage : texts.status(response.status));
    }
    var newConfig = JSON.parse(configMatch[1]);
    if (newConfig.error) {
      throw newConfig.error.status === 404
        ? loadError(texts.notFound, texts.chooseInMenu, newConfig.error.id)
        : loadError(texts.failed, texts.tryLater, newConfig.error.id);
    }
    return { config: newConfig, title: doc.title, language: doc.documentElement.lang, report: reportOf(newConfig.initialContextBase64) };
  }

  // The report that the reader sees, not the one that waits or fades out.
  _shownReport() {
    return this.querySelector('bn-context:not(.bino-next, .bino-old)');
  }

  // Draws the report where the reader does not see it. In the paged view this is
  // one page, pageIn says which one.
  async _drawHidden(report, pageIn, signal) {
    // The first report must be in the page. Without the engine it never comes.
    await Promise.race([this._started, sleep(2000)]);
    if (signal.aborted) return;
    initialContextBase64 = '';
    var old = this._shownReport();
    this._oldSeparator = old && old.getAttribute('group-separator');
    this._mustCover = !!old && this._oldSeparator !== report.getAttribute('group-separator');
    if (this._mustCover) {
      // The engine has one group separator for the document: it would draw the
      // old report again with the new one. So the old report goes out of view
      // and gives its separator up.
      this._covered = this._measurePage();
      if (config.shell?.layout === 'stage') { // a small window can get large later
        this._pages?.drawAgain();
        this._fit.rebind();
      }
      old.removeAttribute('group-separator');
    }
    this._pages?.stop();
    var pages = this._nextPages = this._takePages(report);
    pages.at = pageIn(pages);
    pages.setPaged(this._isPaged(pages));
    report.classList.add('bino-next');
    report.inert = true;
    this._next = report;
    // The engine adds the paper size of this report to the document. The one of the
    // report in view has to count until the swap.
    this._paper = document.createElement('style');
    this._paper.textContent = Array.from(document.querySelectorAll('style[data-bn-page-size]'), function(style) { return style.textContent; }).pop() || '';
    report.append(this._paper);
    // Before the old report: the engine takes the paper size from the first one in the document.
    this._notPrinted.after(report);
    this._fit.rebind();
    // In stage the page has its size before the reader sees it.
    var isReady = () => Promise.all([whenQuiet(report, signal),
      this.stage && pages.paged && Promise.race([pages.drawCurrent(), sleep(2000)])]);
    await isReady();
    // The reader can turn the page while the report loads.
    while (pages.paged && pages.at !== pageIn(pages) && !signal.aborted) {
      pages.show(pageIn(pages));
      await isReady();
    }
  }

  // Shows the hidden report in place of the old one.
  _swap(keepScroll) {
    var next = this._next;
    var old = this._shownReport();
    var outlet = this._outlet;
    var scrollTop = keepScroll ? outlet.scrollTop : 0;
    var oldTop = old && old.getBoundingClientRect().top;
    var oldHeight = this._pages?.paged && old?.offsetHeight;
    this._next = null;
    this._paper.remove();
    this._removeBanners();
    next.classList.remove('bino-next');
    next.inert = false;
    if (old && this._covered) {
      old.remove();
    } else if (old) {
      old.classList.add('bino-old');
      old.inert = true;
      var fit = this._fit;
      setTimeout(function() {
        old.remove();
        fit.rebind();
      }, 200);
    }
    this._showPages(this._nextPages);
    this._nextPages = null;
    this._pages.drawRest();
    outlet.scrollTop = scrollTop;
    if (old) {
      // It fades out where the reader has it, and does not make the page longer.
      var top = oldTop - outlet.getBoundingClientRect().top + outlet.scrollTop;
      old.style.top = top + 'px';
      old.style.height = (oldHeight || Math.max(0, Math.max(next.offsetHeight, outlet.clientHeight) - top)) + 'px';
    }
  }

  // The controls show where the click goes to, before the page is there.
  _showTarget(url, samePath) {
    this._path = samePath ? currentPath : pathOf(url);
    if (samePath) this._query = new URL(url, window.location.origin).search;
    this._loading = true;
  }

  // What the reader sees while the page loads, counted from the click.
  _startFeedback(url, samePath) {
    var self = this;
    var title = entryAt(url)?.title;
    this._timers.forEach(clearTimeout);
    this._loadingText = '';
    this._late = false;
    this._mustCover = false;
    this._timers = [
      setTimeout(function() {
        self._busy = true;
        self._covered = (!samePath || self._mustCover) && self._measurePage();
        var report = self._shownReport();
        if (report) report.classList.toggle('bino-pale', !self._covered);
      }, 100),
      setTimeout(function() { self._loadingText = texts.loading(title); }, 600),
      setTimeout(function() { self._late = true; }, 3000),
    ];
  }

  _endFeedback() {
    this._timers.forEach(clearTimeout);
    this._busy = false;
    this._covered = false;
    this._loadingText = '';
    this._late = false;
    var report = this._shownReport();
    if (report) report.classList.remove('bino-pale');
  }

  // Gives the empty page the size of the page that the reader sees now, and puts
  // it where the first one starts, or with isNew where that page is. False when no
  // page is shown.
  _measurePage(isNew) {
    var inView = this._pages?.paged ? '.bino-current' : 'bn-layout-page';
    var boxes = Array.from(this.querySelectorAll('bn-context:not(.bino-next, .bino-old) > ' + inView), function(page) {
      var box = page.getBoundingClientRect();
      if (!page.matches('.bino-draws')) return box;
      // It has no scale now, and the reader sees an empty page with the scale in its place, see serve.css.
      var scale = page.style.getPropertyValue('--bino-fit-scale');
      return new DOMRect(box.x + box.width * (1 - scale) / 2, box.y, box.width * scale, box.height * scale);
    });
    var outlet = this._outlet.getBoundingClientRect();
    var box = boxes.find(function(box) { return box.bottom > outlet.top; });
    if (!box) return false;
    this._emptyPage = {
      top: (isNew ? box.top : boxes[0].top + this._outlet.scrollTop) - outlet.top + 'px',
      left: box.left - outlet.left + 'px',
      width: box.width + 'px',
      height: box.height + 'px'
    };
    return true;
  }

  // Ends the load that runs. The report in view stays.
  _stopLoad() {
    if (!this._load) return;
    this._load.stop.abort();
    this._load = null;
    if (this._next) {
      this._next.remove();
      this._next = null;
      this._nextPages.stop();
      this._nextPages = null;
      this._pages?.drawRest();
      var old = this._shownReport();
      if (old) {
        if (this._oldSeparator) old.setAttribute('group-separator', this._oldSeparator);
        // The engine writes the paper size of the old report again after a change in it.
        var mark = document.createComment('');
        old.append(mark);
        mark.remove();
      }
      this._fit.rebind();
    }
  }

  // Ends the load, and the controls go back to the page that is shown.
  async _giveUp() {
    this._stopLoad();
    this._endFeedback();
    this._path = currentPath;
    this._query = new URL(this._shownURL, window.location.origin).search;
    this._loading = false;
    if (this._mustCover) {
      // The engine draws the old report again, now with its own separator.
      this._covered = this._measurePage();
      await whenQuiet(this._shownReport());
      if (this._load) return;
      this._covered = false;
    }
    this._restoreFocus();
  }

  // The covered report and Cancel lose the focus while a page loads.
  async _restoreFocus() {
    await this.updateComplete;
    if (!mayFocus() || document.activeElement !== document.body) return;
    this._focused.focus({ preventScroll: true });
    if (this._focused !== document.body && document.activeElement === document.body) this._focusStart();
  }

  _focusStart() {
    if (this.topbar && this.renderRoot.querySelector('bino-menu').focusCurrent()) return;
    if (this.stage) {
      // The button of an open menu, so that the menu stays open.
      (this.renderRoot.querySelector('#dock [open] > .button') || this.renderRoot.querySelector('#dock .button')).focus({ preventScroll: true });
      return;
    }
    this.renderRoot.querySelector(this.sheetOpen ? '#close' : 'h1').focus({ preventScroll: true });
  }

  // Like _giveUp, and the address goes back too: Back and Forward change it before the page loads.
  _cancelLoad() {
    this._giveUp();
    if (this._shownURL === addressURL()) return;
    var steps = this._shownEntry - history.state;
    if (steps) {
      history.go(steps);
    } else { // an entry without a number, that the script of an older version made
      history.replaceState(history.state, '', this._shownURL);
    }
  }

  _onPopState() {
    // Back while a click still loads takes the click back. An entry of an older
    // script has no number.
    var load = this._load;
    if (load?.isClick && history.state !== null && history.state < this._shownEntry) {
      this._giveUp();
      history.go(this._shownEntry - history.state);
      return;
    }
    if (this._shownURL !== addressURL()) {
      // A #place while Back loads. The browser makes the entry, so it has no number yet.
      if (history.state === null && load?.isBack && load.url === addressURL() && load.entry !== null) history.replaceState(load.entry + 1, '');
      this._loadContent(addressURL(), false);
      return;
    }
    // Another #place of this page, or the way back from a page that still loads.
    // The browser makes the entry of a #place, so it has no number yet.
    if (history.state === null) history.replaceState(this._shownEntry + 1, '');
    var isMove = history.state !== this._shownEntry;
    this._shownEntry = history.state;
    if (this._load?.isBack) this._giveUp();
    if (isMove) this._showPlace(window.location.hash);
    this._syncAddress();
  }

  _showPlace(hash) {
    var pages = this._pages;
    if (!pages) return;
    if (pages.paged) {
      pages.show(pages.pageOf(hash));
      this.requestUpdate();
    } else if (/^#page=/.test(hash)) { // the browser goes to all others itself
      this._scrollToPage(pages.pageOf(hash));
    }
  }

  _showLoadError(error) {
    if (this._loadError) this._loadError.remove();
    this._loadError = this._addBanner(html`
      <strong>${texts.loadFailedTitle}</strong>
      <p>${error.message} ${error.help || texts.tryAgain}</p>
      ${error.id ? html`<p>${texts.errorID(error.id)}</p>` : ''}
      <p>${texts.notChanged}</p>`);
  }
}

customElements.define('bino-serve-shell', BinoServeShell);

// A click on a link to a route loads it without a new page. The link can be in the
// menu, in the header or in a component of the report.
document.addEventListener('click', function(e) {
  if (e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  var link = e.composedPath().find(function(el) { return el.matches?.('a[href]'); });
  if (!link || (link.getAttribute('target') || '_self') !== '_self') return;

  var href = link.getAttribute('href');
  if (!href || href.startsWith('http') || href.startsWith('//') || href.startsWith('#')) return;

  var url = new URL(href, window.location.origin);
  var entry = entryAt(url.pathname);
  var shell = document.querySelector('bino-serve-shell');
  if (entry && shell) {
    e.preventDefault();
    shell._follow(entry, url.search, url.hash);
  }
});

// Handle browser back/forward. A move to another #place of the page comes here too.
window.addEventListener('popstate', function() {
  var shell = document.querySelector('bino-serve-shell');
  if (shell) shell._onPopState();
});

// Start with the address that the server knows. An error page keeps the address of the visitor.
// The state of an entry is its number in the history, so that a failed Back finds the way back.
if (!config.error) {
  history.replaceState(history.state || 0, '', currentURL + window.location.hash);
}
