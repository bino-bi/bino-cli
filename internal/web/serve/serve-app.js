import { LitElement, html, css, render } from 'lit';
import { decodeBase64, swapContext } from '../shared/dom-utils.js';
import { createFitScaler } from './fit-scale.js';
import './components/bino-control-panel.js';

var config = window.__binoServeConfig || {};
var routes = config.routes || {};
var queryParams = config.queryParams || [];
var missingParams = config.missingParams || [];
var invalidParams = config.invalidParams || [];
var currentPath = config.currentPath || '/';
var currentURL = config.currentURL || '/';
var initialContextBase64 = config.initialContextBase64 || '';

// The address without a #place in the page.
function addressURL() {
  return window.location.pathname + window.location.search;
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
  };

  static styles = css`
    :host {
      display: flex;
      width: 100%;
      height: 100%;
    }
    #outlet {
      flex: 1;
      min-width: 0;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    :host([narrow][sidebar-open]) #outlet {
      overflow: hidden;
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
  }

  render() {
    return html`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="outlet"><slot></slot></div>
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
    this._shownURL = addressURL();

    // Set initial config on the control panel
    if (this._controlPanel) {
      this._controlPanel.updateConfig({
        routes: routes,
        queryParams: queryParams,
        missingParams: missingParams,
        invalidParams: invalidParams,
        currentPath: currentPath,
        readAt: config.readAt
      });
    }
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
    var self = this;
    import('../shared/dom-utils.js').then(function(mod) {
      mod.waitForEngine().then(function() {
        self._injectInitialContent();
      });
    });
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
    var bnContext = document.querySelector('bn-context');
    if (bnContext) bnContext.remove();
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
  _loadContent(url, push) {
    var self = this;
    // Only the latest load may touch the page, so a slow older response
    // cannot show its report under a newer URL.
    var seq = this._loadSeq = (this._loadSeq || 0) + 1;
    if (!push) {
      // The URL now names a page that is not shown yet.
      this._urlAhead = true;
    }
    var context = document.querySelector('bn-context');
    if (context) {
      context.style.opacity = '0.5';
    }

    if (this._controlPanel) {
      this._controlPanel.setLoading(true);
    }

    var parser = new DOMParser();

    function load(retry) {
      return fetch(url, {
        headers: { 'X-Requested-With': 'bino-serve' }
      })
      .then(function(response) {
        // A proxy says so while it starts the server.
        var wait = response.headers.get('Retry-After');
        if (retry && response.status === 503 && wait && wait <= 30) {
          return new Promise(function(resolve) { setTimeout(resolve, wait * 1000); })
            .then(function() { return seq === self._loadSeq ? load(false) : null; });
        }
        return response.text().then(function(text) { return { response: response, text: text }; });
      });
    }

    load(true)
    .catch(function() {
      throw new Error('The server did not answer.');
    })
    .then(function(answer) {
      if (seq !== self._loadSeq) return;
      var doc = parser.parseFromString(answer.text, 'text/html');

      // Extract the config script data from the new page. The parameter form
      // and the error pages have one too. An answer of a proxy has none.
      var configEl = doc.getElementById('bino-serve-config');
      if (!configEl) {
        throw new Error(answer.response.ok ? 'The answer is no page of this report.'
          : 'The server answered with HTTP ' + answer.response.status + '.');
      }

      var configText = configEl.textContent;
      var configMatch = configText.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);
      var newConfig = {};
      if (configMatch && configMatch[1]) {
        try {
          newConfig = JSON.parse(configMatch[1]);
        } catch (e) {
          console.error('bino: failed to parse config', e);
        }
      }

      // Update local state from new config
      var newMissingParams = newConfig.missingParams || [];
      var newQueryParams = newConfig.queryParams || [];
      var newCurrentPath = newConfig.currentPath || currentPath;
      var newContextBase64 = newConfig.initialContextBase64 || '';

      missingParams = newMissingParams;
      invalidParams = newConfig.invalidParams || [];
      // An error page has no options of a DataSet.
      if (!newConfig.error || newCurrentPath !== currentPath) {
        queryParams = newQueryParams;
      }
      currentPath = newCurrentPath;

      var currentContext = document.querySelector('bn-context');

      if (newContextBase64) {
        var newContextHtml = decodeBase64(newContextBase64);
        var contextDoc = parser.parseFromString(newContextHtml, 'text/html');
        var newContext = contextDoc.querySelector('bn-context');
        if (newContext) {
          if (currentContext) {
            currentContext.replaceWith(newContext);
          } else {
            // Append as light DOM child of the shell so it slots into the outlet
            self.appendChild(newContext);
          }
          self._removeBanners();
          self._fit.rebind();
          self._outlet.scrollTop = 0;
        }
      } else if (newConfig.error) {
        self._showPageError(newConfig.error);
      } else if (missingParams.length > 0) {
        self._showMissingParamsMessage();
      }

      // Update the control panel with new config. It reads the query of the page from the URL.
      if (push) {
        history.pushState(null, '', url);
      }
      // Not before pushState: the entry of the old page would get this title.
      var newTitle = doc.querySelector('title');
      if (newTitle) {
        document.title = newTitle.textContent;
      }
      if (self._controlPanel) {
        self._controlPanel.updateConfig({
          routes: routes,
          queryParams: queryParams,
          missingParams: missingParams,
          invalidParams: invalidParams,
          currentPath: currentPath,
          readAt: newConfig.readAt
        });
        self._controlPanel.setLoading(false);
      }
      self._syncChrome();
      self._shownURL = addressURL();
      self._urlAhead = false;
    })
    .catch(function(err) {
      if (seq !== self._loadSeq) return;
      console.error('bino: navigation failed', err);
      if (self._controlPanel) self._controlPanel.setLoading(false);
      if (push && !self._urlAhead) {
        // The URL was not changed, so the old report still matches it.
        if (context) {
          context.style.opacity = '1';
        }
        self._showLoadError(err.message, true);
        return;
      }
      // Back/forward already changed the URL: do not leave the old report under it.
      self._showLoadError(err.message);
      self._urlAhead = false;
    });
  }

  // keep: the page that is shown stays, with the message above it.
  _showLoadError(reason, keep) {
    if (this._loadError) this._loadError.remove();
    if (!keep) {
      this._clearPage();
      if (this._controlPanel) this._controlPanel.readAt = '';
      this._shownURL = null;
      document.title = 'The page could not be loaded';
    }
    var below = this.querySelector('bn-context, .bino-missing-params-banner');
    this._loadError = this._addBanner(html`
      <strong>The page could not be loaded</strong>
      <p>${reason} Try again, or reload this page.</p>
      ${below ? html`<p>The page below has not changed.</p>` : ''}`);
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
  if (shell && (shell._urlAhead || shell._shownURL !== addressURL())) {
    shell._loadContent(addressURL(), false);
  }
});

// Start with the address that the server knows. An error page keeps the address of the visitor.
if (!config.error) {
  history.replaceState(null, '', currentURL + window.location.hash);
}
