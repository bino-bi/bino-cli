import { LitElement, html, css, render } from 'lit';
import { styleMap } from 'lit/directives/style-map.js';
import { decodeBase64, swapContext, waitForEngine } from '../shared/dom-utils.js';
import { createFitScaler } from './fit-scale.js';
import { whenQuiet } from './quiet.js';
import './components/bino-control-panel.js';

var config = window.__binoServeConfig || {};
var routes = config.routes || {};
var queryParams = config.queryParams || [];
var missingParams = config.missingParams || [];
var invalidParams = config.invalidParams || [];
var currentPath = config.currentPath || '/';
var currentURL = config.currentURL || '/';
var readAt = config.readAt;
var initialContextBase64 = config.initialContextBase64 || '';

// The address without a #place in the page.
function addressURL() {
  return window.location.pathname + window.location.search;
}

// The path of an address, encoded as the browser does it.
function pathOf(address) {
  return new URL(address, window.location.origin).pathname;
}

// The element with the focus, also in a shadow root.
function focusedElement() {
  var el = document.activeElement;
  while (el?.shadowRoot?.activeElement) el = el.shadowRoot.activeElement;
  return el;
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
    throw loadError('The server did not answer.');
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
 * bino-serve-shell: top-level layout that renders the sidebar + outlet.
 *
 * The shell owns the responsive state: >=1024px the panel is pinned in-flow
 * (collapsible), below that it becomes an off-canvas drawer with a scrim.
 * The document never scrolls - #outlet owns all report scrolling.
 */
class BinoServeShell extends LitElement {
  static properties = {
    narrow: { type: Boolean, reflect: true },
    sidebarOpen: { type: Boolean, reflect: true, attribute: 'sidebar-open' },
    chromeless: { type: Boolean, reflect: true },
    // What the reader sees while a page loads.
    _busy: { state: true },
    _covered: { state: true }, // an empty page hides the report
    _loadingText: { state: true },
    _late: { state: true },
  };

  static styles = css`
    :host {
      display: flex;
      width: 100%;
      height: 100%;
    }
    #content {
      flex: 1;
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
    :host([narrow][sidebar-open]) #outlet {
      overflow: hidden;
    }
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-bg);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-fast);
    }
    #frame > div {
      position: absolute;
      box-sizing: border-box;
      background: var(--bino-gray-100);
      border: 1px solid var(--bino-border);
    }
    #progress {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      overflow: hidden;
      background: var(--bino-celeste-200);
    }
    #progress::before {
      content: '';
      display: block;
      width: 30%;
      height: 100%;
      background: var(--bino-primary);
      animation: progress 1.2s linear infinite;
    }
    @keyframes progress {
      from { transform: translateX(-100%); }
      to { transform: translateX(334%); }
    }
    @media (prefers-reduced-motion: reduce) {
      #progress::before {
        width: 100%;
        animation: none;
      }
    }
    #loading {
      position: absolute;
      left: 50%;
      bottom: calc(var(--bino-space-lg) + env(safe-area-inset-bottom, 0px));
      transform: translateX(-50%);
      display: flex;
      align-items: center;
      gap: var(--bino-space-md);
      box-sizing: border-box;
      width: max-content;
      max-width: calc(100% - 2 * var(--bino-space-md));
      font-size: var(--bino-font-size-md);
    }
    #loading.shown {
      padding: var(--bino-space-sm) var(--bino-space-md);
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      box-shadow: var(--bino-shadow-dropdown);
    }
    #loading p {
      margin: 0;
      overflow-wrap: anywhere;
    }
    #loading button {
      flex-shrink: 0;
      min-height: 36px;
      padding: 0 var(--bino-space-md);
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      color: var(--bino-text);
      font: inherit;
      cursor: pointer;
    }
    #loading button:hover {
      background: var(--bino-surface-hover);
    }
    #sidebar-toggle {
      position: fixed;
      top: calc(var(--bino-space-sm) + env(safe-area-inset-top, 0px));
      left: calc(var(--bino-space-sm) + env(safe-area-inset-left, 0px));
      width: 44px;
      height: 44px;
      z-index: var(--bino-z-modal);
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0;
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      color: var(--bino-text-muted);
      box-shadow: var(--bino-shadow-header);
      cursor: pointer;
      -webkit-tap-highlight-color: transparent;
    }
    #sidebar-toggle:hover {
      background: var(--bino-surface-hover);
    }
    :host([chromeless]) #sidebar-toggle {
      display: none;
    }
    #scrim {
      position: fixed;
      inset: 0;
      background: var(--bino-scrim);
      z-index: var(--bino-z-panel);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-normal);
    }
    :host([narrow][sidebar-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    @media print {
      #frame,
      #progress,
      #loading,
      #sidebar-toggle,
      #scrim {
        display: none !important;
      }
    }
  `;

  constructor() {
    super();
    this.narrow = false;
    this.sidebarOpen = true;
    this.chromeless = false;
    this._busy = false;
    this._covered = false;
    this._emptyPage = {}; // its position and size
    this._loadingText = '';
    this._late = false;
    this._timers = [];
    this._load = null; // the load that runs: its AbortController, and if it is a Back or Forward
    this._next = null; // the report that waits hidden for its swap
  }

  render() {
    return html`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="content">
        <div id="outlet" ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered ? 'shown' : ''} aria-hidden="true"><div style=${styleMap(this._emptyPage)}></div></div>
        ${this._busy ? html`<div id="progress" aria-hidden="true"></div>` : ''}
        <div id="loading" class=${this._loadingText ? 'shown' : ''}>
          <p role="status" aria-live="polite">${this._loadingText}${this._late ? ' This takes longer than usual.' : ''}</p>
          ${this._late ? html`<button type="button" @click=${this._cancelLoad}>Cancel</button>` : ''}
        </div>
      </div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen ? 'true' : 'false'}
        aria-label=${this.sidebarOpen ? 'Close sidebar' : 'Open sidebar'}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen
          ? html`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`
          : html`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `;
  }

  firstUpdated() {
    this._controlPanel = this.renderRoot.querySelector('bino-control-panel');
    this._outlet = this.renderRoot.getElementById('outlet');
    this._fit = createFitScaler(this._outlet);
    this._pageIsShown();
    this._syncChrome();

    // Responsive mode: pinned sidebar >=1024px, off-canvas drawer below
    this._mq = window.matchMedia('(min-width: 1024px)');
    this._mq.addEventListener('change', this._syncMode.bind(this));
    this._syncMode();

    document.addEventListener('keydown', this._onKeydown.bind(this));

    // Listen for control panel events
    this.addEventListener('bino-apply-params', this._onApplyParams.bind(this));
    this.addEventListener('bino-navigate', this._onNavigate.bind(this));

    // Handle initial content
    this._initContent();
  }

  // The panel gets the data of the page, and the page is the one that a failed
  // load goes back to.
  _pageIsShown() {
    this._shownURL = addressURL();
    this._shownEntry = history.state;
    this._controlPanel.updateConfig({
      routes: routes,
      queryParams: queryParams,
      missingParams: missingParams,
      invalidParams: invalidParams,
      currentPath: currentPath,
      query: window.location.search,
      readAt: readAt
    });
    this._controlPanel.setLoading(false);
  }

  _syncMode() {
    var wide = this._mq.matches;
    this.narrow = !wide;
    // Breakpoint defaults: pinned starts open, drawer starts closed
    this.sidebarOpen = wide;
    if (this._controlPanel) {
      this._controlPanel.mode = wide ? 'pinned' : 'drawer';
      this._controlPanel.open = this.sidebarOpen;
    }
  }

  _syncChrome() {
    this.chromeless = Object.keys(routes).length === 0 && queryParams.length === 0;
  }

  _toggleSidebar() {
    this.sidebarOpen = !this.sidebarOpen;
    if (this._controlPanel) {
      this._controlPanel.open = this.sidebarOpen;
      if (this.narrow && this.sidebarOpen) {
        this._controlPanel.focusFirst();
      }
    }
  }

  _closeSidebar() {
    if (!this.sidebarOpen) return;
    this.sidebarOpen = false;
    if (this._controlPanel) {
      this._controlPanel.open = false;
    }
    var toggle = this.renderRoot.getElementById('sidebar-toggle');
    if (toggle) toggle.focus();
  }

  _onKeydown(e) {
    if (e.key === 'Escape' && this.narrow && this.sidebarOpen) {
      this._closeSidebar();
    }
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
    var title = invalidParams.length === 0 ? 'Required parameters missing'
      : invalidParams.length === 1 ? 'This value cannot be used' : 'These values cannot be used';
    this._addBanner(html`
      <strong>${title}</strong>
      ${invalidParams.map(function(invalid) {
        var param = queryParams.find(function(p) { return p.name === invalid.name; });
        return html`<p>${param.label || param.name}: "${invalid.value}" is not allowed. ${invalid.reason}</p>`;
      })}
      ${missingParams.length > invalidParams.length ? html`<p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p>` : ''}`);
  }

  // error is what the server says when it has no report for the address.
  _showPageError(error) {
    this._clearPage();
    this._addBanner(html`
      ${error.status === 404
        ? html`<strong>Page not found</strong><p>There is no page at this address. Choose a page in the menu.</p>`
        : html`<strong>This page could not be loaded</strong><p>Something went wrong on the server. Try again later.</p>`}
      <p>Error ID: ${error.id}. Please add it when you report this problem.</p>`);
  }

  _onApplyParams(e) {
    if (this.narrow) this._closeSidebar();
    var params = e.detail.params;
    var newURL = currentPath;
    var queryString = params.toString();
    if (queryString) {
      newURL += '?' + queryString;
    }
    this._navigateTo(newURL);
  }

  _onNavigate(e) {
    if (this.narrow) this._closeSidebar();
    var path = e.detail.path;
    this._navigateTo(path);
  }

  _navigateTo(url) {
    if (config.error) {
      // The head of an error page has no fonts and no scripts of the report.
      window.location.assign(url);
      return;
    }
    this._loadContent(url, true);
  }

  // push: add a history entry once the content is shown. Back/forward loads
  // pass false, since the browser has already moved the URL.
  async _loadContent(url, push) {
    if (!this._load) this._focused = focusedElement();
    // The latest click wins. The server stops the older request too.
    this._stopLoad();
    var stop = new AbortController();
    this._load = { stop: stop, isBack: !push };
    var samePath = pathOf(url) === pathOf(currentPath);
    this._showTarget(url, samePath);
    this._startFeedback(url, samePath);
    try {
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
    queryParams = page.config.queryParams || [];
    currentPath = page.config.currentPath || currentPath;
    readAt = page.config.readAt;
    if (page.report) {
      this._swap(samePath && push);
    } else {
      this._showMissingParamsMessage();
    }
    if (push) {
      history.pushState(history.state + 1, '', url);
    }
    // Not before pushState: the entry of the old page would get this title.
    document.title = page.title;
    this._load = null;
    this._endFeedback();
    this._pageIsShown();
    this._syncChrome();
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
      throw loadError('Too many requests.', wait > 0 ? 'Try again in ' + wait + (wait === '1' ? ' second.' : ' seconds.') : 'Try again later.');
    }

    // Extract the config script data from the new page. The parameter form
    // and the error pages have one too. An answer of a proxy has none.
    var parser = new DOMParser();
    var doc = parser.parseFromString(text, 'text/html');
    var configText = doc.getElementById('bino-serve-config')?.textContent || '';
    var configMatch = configText.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);
    if (!configMatch) {
      throw loadError(response.ok ? 'The answer is no page of this report.'
        : 'The server answered with HTTP ' + response.status + '.');
    }
    var newConfig = JSON.parse(configMatch[1]);
    if (newConfig.error) {
      throw newConfig.error.status === 404
        ? loadError('There is no page at this address.', 'Choose a page in the menu.', newConfig.error.id)
        : loadError('Something went wrong on the server.', 'Try again later.', newConfig.error.id);
    }
    var report = parser.parseFromString(decodeBase64(newConfig.initialContextBase64), 'text/html').querySelector('bn-context');
    return { config: newConfig, title: doc.title, report: report };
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
    if (samePath) {
      this._controlPanel.updateConfig({ currentPath: currentPath, query: new URL(url, window.location.origin).search, readAt: readAt });
    } else {
      this._controlPanel.currentPath = Object.keys(routes).find(function(path) { return pathOf(path) === pathOf(url); });
    }
    this._controlPanel.setLoading(true);
  }

  // What the reader sees while the page loads, counted from the click.
  _startFeedback(url, samePath) {
    var self = this;
    var title = routes[this._controlPanel.currentPath] || 'the page';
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
      setTimeout(function() { self._loadingText = 'Loading ' + title + '.'; }, 600),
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
    this._controlPanel.currentPath = currentPath;
    this._controlPanel.query = new URL(this._shownURL, window.location.origin).search;
    this._controlPanel.setLoading(false);
    if (this._mustCover) {
      // The engine draws the old report again, now with its own separator.
      this._covered = this._measurePage();
      await whenQuiet(this._shownReport());
      if (this._load) return;
      this._covered = false;
    }
    this._restoreFocus();
  }

  // The covered report, Cancel and the disabled Apply lose the focus while a page loads.
  async _restoreFocus() {
    await Promise.all([this.updateComplete, this._controlPanel.updateComplete]);
    // In a frame, focus() would take the focus from the page around it.
    var here = window.parent === window || document.hasFocus();
    if (here && document.activeElement === document.body) this._focused.focus({ preventScroll: true });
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
      <strong>The page could not be loaded</strong>
      <p>${error.message} ${error.help || 'Try again, or reload this page.'}</p>
      ${error.id ? html`<p>Error ID: ${error.id}. Please add it when you report this problem.</p>` : ''}
      <p>The page below has not changed.</p>`);
  }
}

customElements.define('bino-serve-shell', BinoServeShell);

// Intercept link clicks for seamless navigation
document.addEventListener('click', function(e) {
  var link = e.target.closest('a[href]');
  if (!link) return;

  var href = link.getAttribute('href');
  if (!href || href.startsWith('http') || href.startsWith('//') || href.startsWith('#')) return;

  var url = new URL(href, window.location.origin);
  var path = url.pathname;

  if (routes.hasOwnProperty(path)) {
    e.preventDefault();
    var shell = document.querySelector('bino-serve-shell');
    if (shell) {
      shell._navigateTo(path + url.search);
    }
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
