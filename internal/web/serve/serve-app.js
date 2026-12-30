import { LitElement, html, css, nothing, render } from 'lit';
import { styleMap } from 'lit/directives/style-map.js';
import { decodeBase64, swapContext, waitForEngine } from '../shared/dom-utils.js';
import { createFitScaler } from './fit-scale.js';
import { whenQuiet } from './quiet.js';
import { chipsOf, isMissing, labelOf, namesOf, pick, resetChanges, withChanges } from './filter-state.js';
import { icons } from './icons.js';
import { textsFor } from './texts.js';
import { base } from './components/base.js';
import './components/bino-chips.js';
import './components/bino-filters.js';
import './components/bino-markup.js';
import './components/bino-menu.js';
import './components/bino-status.js';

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
var foldedKey = 'bino-serve-folded'; // in the storage of the browser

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

// The element with the focus, also in a shadow root.
function focusedElement() {
  var el = document.activeElement;
  while (el?.shadowRoot?.activeElement) el = el.shadowRoot.activeElement;
  return el;
}

function escapeHTML(text) {
  var element = document.createElement('p');
  element.textContent = text;
  return element.outerHTML;
}

function isStoredFolded() {
  try {
    return !!window.localStorage.getItem(foldedKey);
  } catch {
    return false;
  }
}

function sleep(ms) {
  return new Promise(function(resolve) { setTimeout(resolve, ms); });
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
 * The parts are components of their own. This one places them: from 1024px on a
 * column with the menu and the filters, that folds to a narrow bar. Below that
 * the column is a sheet that opens over the report.
 * The document never scrolls - #outlet owns all report scrolling.
 */
class BinoServeShell extends LitElement {
  static properties = {
    narrow: { type: Boolean, reflect: true },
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
    :host([chromeless]) {
      grid: 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar) {
      display: none;
    }
    #side, #bar, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar {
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
    #middle > * {
      padding: 14px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #read-at {
      margin: 0;
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #footer {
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
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-shell-canvas);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-fast);
    }
    #frame > div {
      position: absolute;
      background: var(--bino-surface);
      box-shadow: 0 10px 28px rgb(17 22 26 / 0.16);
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
      background: var(--bino-shell-accent);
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
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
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
      #frame,
      #progress,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];

  constructor() {
    super();
    this._mq = window.matchMedia('(min-width: 1024px)');
    this._syncMode();
    this.chromeless = false;
    this._path = currentPath;
    this._query = window.location.search;
    this._epoch = 0;
    this._loading = false;
    this._busy = false;
    this._covered = false;
    this._emptyPage = {}; // its position and size
    this._loadingText = '';
    this._late = false;
    this._timers = [];
    this._load = null; // the load that runs: its AbortController, its address, and if it is a Back or Forward
    this._next = null; // the report that waits hidden for its swap
  }

  render() {
    var entry = entryAt(this._path);
    var chips = chipsOf(queryParams, this._query, fixedParams, texts);
    var canReset = chips.some(function(chip) { return chip.changes; });
    var active = new Set(chips.map(function(chip) { return chip.param; })).size;
    var isCovered = this.narrow && this.sheetOpen;
    return html`
      <aside id="side" aria-label=${texts.sidebar} role=${this.narrow ? 'dialog' : nothing} aria-modal=${this.narrow ? 'true' : nothing}
        ?inert=${this.narrow && !this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${config.shell?.header || escapeHTML(config.shell?.title || '')}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded ? 'false' : 'true'} title=${this.folded ? texts.unfold : texts.fold}
            aria-label=${this.folded ? texts.unfold : texts.fold} @click=${() => this._setFolded(!this.folded)}>${icons.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${texts.close} @click=${this._closeSheet}>${icons.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${menu} .current=${entry} .loading=${this._loading && entry !== entryAt(currentPath)} .query=${this._query}
            .folded=${this.folded} .texts=${texts}></bino-menu>
          <bino-filters ?hidden=${this.folded || !queryParams.length} .params=${queryParams} .query=${this._query}
            .pageQuery=${new URL(this._shownURL || currentURL, window.location.origin).search} .invalid=${invalidParams} .fixed=${fixedParams}
            .canReset=${canReset} .epoch=${this._epoch} .texts=${texts}></bino-filters>
          <div id="open-filters" ?hidden=${!this.folded || !queryParams.length}>
            <button type="button" class="icon-button" title=${texts.openFilters(0)} aria-label=${texts.openFilters(active)}
              @click=${this._openFilters}>${icons.filter}${active ? html`<span class="count">${active}</span>` : ''}</button>
          </div>
          <p id="read-at" ?hidden=${this.folded || !readAt}>${readAt ? html`${texts.readAt} <time datetime=${readAt}>${new Date(readAt).toLocaleString(texts.locale, { dateStyle: 'medium', timeStyle: 'short' })}</time>` : ''}</p>
        </div>
        <bino-markup id="footer" ?hidden=${this.folded || !config.shell?.footer} .markup=${config.shell?.footer}></bino-markup>
      </aside>
      <header id="bar" ?inert=${isCovered}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen ? 'true' : 'false'} aria-label=${texts.openSheet} @click=${this._openSheet}>${icons.menu}</button>
        <h1 tabindex="-1">${entry ? entry.title : texts.notFoundTitle}</h1>
        <bino-chips ?hidden=${!chips.length} .chips=${chips} .texts=${texts}></bino-chips>
      </header>
      <main id="content" ?inert=${isCovered}>
        <div id="outlet" aria-busy=${this._loading ? 'true' : 'false'} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered ? 'shown' : ''} aria-hidden="true"><div style=${styleMap(this._emptyPage)}></div></div>
        ${this._busy ? html`<div id="progress" aria-hidden="true"></div>` : ''}
      </main>
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${texts}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `;
  }

  firstUpdated() {
    this._outlet = this.renderRoot.getElementById('outlet');
    this._fit = createFitScaler(this._outlet);
    this._pageIsShown();

    this._mq.addEventListener('change', this._syncMode.bind(this));
    document.addEventListener('keydown', this._onKeydown.bind(this));
    this.addEventListener('bino-change', this._onChange.bind(this));
    this.addEventListener('bino-reset', this._onReset.bind(this));
    this.addEventListener('bino-cancel', this._cancelLoad.bind(this));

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
    this.folded = !this.narrow && isStoredFolded();
  }

  _setFolded(folded) {
    this.folded = folded;
    try {
      window.localStorage.setItem(foldedKey, folded ? '1' : '');
    } catch {
      // Without a storage it holds until the next page.
    }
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
    var contextHtml = decodeBase64(initialContextBase64);
    var parser = new DOMParser();
    // swapContext operates on the document-level bn-context inside the outlet
    swapContext(contextHtml, parser);
    initialContextBase64 = null;
    this._fit.rebind();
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
    await this.renderRoot.querySelector('bino-chips').updateComplete;
    if (hadFocus && document.activeElement === document.body) this._focusStart();
  }

  // A click on a link to a route. The filters come along when the route changes.
  _follow(entry, search) {
    this._closeSheet();
    if (entry !== entryAt(currentPath)) {
      var own = new URLSearchParams(search);
      // The two ends of a range belong together.
      var ends = queryParams.map(namesOf).filter(function(names) { return own.has(names[0]) || own.has(names[1]); }).flat();
      var names = (entry.params || []).filter(function(name) { return !own.has(name) && !ends.includes(name); });
      search = [pick(this._query, names), own.toString()].filter(Boolean).join('&');
    }
    this._navigateTo(withQuery(entry.path, search.replace(/^\?/, '')));
  }

  _navigateTo(url) {
    this._loadContent(url, true);
  }

  // push: add a history entry once the content is shown. Back/forward loads
  // pass false, since the browser has already moved the URL.
  // wait: only for a change of a filter, the time in ms in which the reader may
  // change it again.
  async _loadContent(url, push, wait) {
    if (!this._load) this._focused = focusedElement();
    // The latest click wins. The server stops the older request too.
    this._stopLoad();
    var stop = new AbortController();
    this._load = { stop: stop, url: url, isBack: !push };
    var samePath = pathOf(url) === pathOf(currentPath);
    this._showTarget(url, samePath);
    this._startFeedback(url, samePath);
    try {
      if (wait) await sleep(wait);
      if (stop.signal.aborted) return;
      if (config.error) {
        // The head of an error page has no fonts and no scripts of the report.
        this._loadWhole(url, push);
        return;
      }
      var page = await this._fetchPage(url, stop.signal, true);
      if (stop.signal.aborted) return;
      if (page.config.version !== config.version) {
        // The server has a new version, and this script and the engine are the old one.
        this._loadWhole(url, push);
        return;
      }
      if (page.report) {
        await loadData(page.report, stop.signal);
        await this._drawHidden(page.report, stop.signal);
        if (stop.signal.aborted) return;
      }
    } catch (err) {
      if (stop.signal.aborted) return;
      console.error('bino: navigation failed', err);
      this._cancelLoad();
      this._showLoadError(err);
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
      this._swap(samePath && push);
    } else {
      this._showMissingParamsMessage();
    }
    if (push && url !== addressURL()) {
      history.pushState(history.state + 1, '', url);
    }
    // Not before pushState: the entry of the old page would get this title.
    document.title = page.title;
    this._load = null;
    this._endFeedback();
    this._pageIsShown();
    if (wait === undefined || !samePath) this._epoch++;
    this._restoreFocus();
  }

  // The browser loads the page. The feedback stays until it is there, and Cancel
  // or another click stops it.
  _loadWhole(url, push) {
    var self = this;
    this._load.stop.signal.addEventListener('abort', function() { window.stop(); });
    // Back can bring this page back as it was left.
    window.addEventListener('pagehide', function() {
      self._load = null;
      self._giveUp();
    }, { once: true });
    if (push) window.location.assign(url);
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
    var parser = new DOMParser();
    var doc = parser.parseFromString(text, 'text/html');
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
    var report = parser.parseFromString(decodeBase64(newConfig.initialContextBase64), 'text/html').querySelector('bn-context');
    return { config: newConfig, title: doc.title, language: doc.documentElement.lang, report: report };
  }

  // The report that the reader sees, not the one that waits or fades out.
  _shownReport() {
    return this.querySelector('bn-context:not(.bino-next, .bino-old)');
  }

  // Draws the report where the reader does not see it.
  async _drawHidden(report, signal) {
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
      old.removeAttribute('group-separator');
    }
    report.classList.add('bino-next');
    report.inert = true;
    this._next = report;
    // The engine adds the paper size of this report to the document. The one of the
    // report in view has to count until the swap.
    this._paper = document.createElement('style');
    this._paper.textContent = Array.from(document.querySelectorAll('style[data-bn-page-size]'), function(style) { return style.textContent; }).pop() || '';
    report.append(this._paper);
    // Before the old report: the engine takes the paper size from the first one in the document.
    this.prepend(report);
    this._fit.rebind();
    await whenQuiet(report, signal);
  }

  // Shows the hidden report in place of the old one.
  _swap(keepScroll) {
    var next = this._next;
    var old = this._shownReport();
    var outlet = this._outlet;
    var scrollTop = keepScroll ? outlet.scrollTop : 0;
    var oldTop = old && old.getBoundingClientRect().top;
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
    this._fit.rebind();
    outlet.scrollTop = scrollTop;
    if (old) {
      // It fades out where the reader has it, and does not make the page longer.
      var top = oldTop - outlet.getBoundingClientRect().top + outlet.scrollTop;
      old.style.top = top + 'px';
      old.style.height = Math.max(0, Math.max(next.offsetHeight, outlet.clientHeight) - top) + 'px';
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
  // it where the first one starts. False when no page is shown.
  _measurePage() {
    var boxes = Array.from(this.querySelectorAll('bn-context:not(.bino-next, .bino-old) > bn-layout-page'), function(page) {
      return page.getBoundingClientRect();
    });
    var outlet = this._outlet.getBoundingClientRect();
    var box = boxes.find(function(box) { return box.bottom > outlet.top; });
    if (!box) return false;
    this._emptyPage = {
      top: boxes[0].top - outlet.top + this._outlet.scrollTop + 'px',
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
    // In a frame, focus() would take the focus from the page around it.
    var isHere = window.parent === window || document.hasFocus();
    if (!isHere || document.activeElement !== document.body) return;
    this._focused.focus({ preventScroll: true });
    if (this._focused !== document.body && document.activeElement === document.body) this._focusStart();
  }

  _focusStart() {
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
    if (this._shownURL !== addressURL()) {
      this._loadContent(addressURL(), false);
      return;
    }
    // Another #place of this page, or the way back from a page that still loads.
    // The browser makes the entry of a #place, so it has no number yet.
    if (history.state === null) history.replaceState(this._shownEntry + 1, '');
    this._shownEntry = history.state;
    if (this._load?.isBack) this._giveUp();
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
    shell._follow(entry, url.search);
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
