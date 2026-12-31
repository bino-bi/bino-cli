import { LitElement, html, css, nothing } from 'lit';
import { styleMap } from 'lit/directives/style-map.js';
import { pick } from '../filter-state.js';
import { mayFocus } from '../focus.js';
import { icons } from '../icons.js';
import { base } from './base.js';
import './bino-popup.js';

var tabGap = 4;

// "Sales by region" is "Sb", "Sales" is "Sa".
function initials(title) {
  var words = title.split(/[^\p{L}\p{N}]+/u).filter(Boolean);
  return words.length > 1 ? words[0][0] + words[1][0] : (words[0] || title).slice(0, 2);
}

// The entries of a group follow each other.
function groupsOf(entries) {
  var groups = [];
  entries.forEach(function(entry) {
    var last = groups.at(-1);
    if (last && last.title === entry.group) last.entries.push(entry);
    else groups.push({ title: entry.group, entries: [entry] });
  });
  return groups;
}

/**
 * bino-menu: the routes of the report as links, one below the other or as tabs.
 * The shell handles the click, so a link also opens in a new tab.
 *
 * A group is a tab that opens its links. The tabs that have no room are in the
 * menu of the last tab, and the current one is always in view.
 */
class BinoMenu extends LitElement {
  static properties = {
    entries: { type: Array },
    current: { type: Object }, // the entry of the page, or of the one that loads
    loading: { type: Boolean },
    query: { type: String }, // a link takes the filters along that its route has
    folded: { type: Boolean, reflect: true },
    tabs: { type: Boolean, reflect: true },
    texts: { type: Object },
    _tip: { state: true },
    _rest: { state: true }, // the entries that have no room as a tab
  };

  static styles = [base, css`
    :host {
      display: block;
    }
    nav {
      position: relative;
    }
    h2 {
      margin: 0 0 6px;
      font-size: 13px;
      font-weight: 600;
      color: var(--bino-shell-muted);
    }
    .group + .group {
      margin-top: 14px;
    }
    a {
      position: relative;
      display: flex;
      gap: 10px;
      align-items: center;
      min-height: 40px;
      margin: 0 -10px;
      padding: 4px 10px;
      border-radius: 8px;
      color: inherit;
      font-weight: 500;
      line-height: 1.3;
      text-decoration: none;
      overflow-wrap: anywhere;
      -webkit-tap-highlight-color: transparent;
    }
    a:hover {
      background: color-mix(in srgb, var(--bino-shell-soft) 55%, transparent);
    }
    a[aria-current] {
      font-weight: 650;
    }
    .title {
      flex: 1;
    }
    .initials {
      display: none;
    }
    #marker {
      position: absolute;
      border-radius: 8px;
      background: var(--bino-shell-soft);
    }
    #marker.placed {
      transition: left var(--bino-shell-glide), top var(--bino-shell-glide),
        width var(--bino-shell-glide), height var(--bino-shell-glide);
    }
    :host([folded]) h2 {
      display: none;
    }
    :host([folded]) .group + .group {
      margin-top: 8px;
      border-top: 1px solid var(--bino-shell-line);
      padding-top: 8px;
    }
    :host([folded]) a {
      justify-content: center;
      width: 40px;
      margin: 0 auto;
      padding: 0;
    }
    :host([folded]) .initials {
      display: block;
    }
    :host([folded]) a[aria-busy="true"] .initials {
      display: none;
    }
    #tip {
      position: fixed;
      z-index: 1;
      transform: translateY(-50%);
      max-width: 260px;
      padding: 5px 10px;
      border-radius: 8px;
      background: var(--bino-shell-text);
      color: var(--bino-shell-background);
      font-size: 13px;
      overflow-wrap: anywhere;
      pointer-events: none;
    }
    .tabs {
      display: flex;
      gap: ${tabGap}px;
    }
    .tabs > li {
      flex: none;
    }
    .tab {
      position: relative;
      display: flex;
      gap: 6px;
      align-items: center;
      max-width: 240px;
      height: 38px;
      min-height: 0;
      margin: 0;
      padding: 0 14px;
      border-radius: 8px;
      color: var(--bino-shell-muted);
      font-weight: 550;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .tab:is(:hover, [aria-current], [aria-expanded="true"]) {
      background: none;
      color: var(--bino-shell-text);
    }
    .tab[aria-current] {
      max-width: min(320px, var(--room)); /* nothing else says which page is open */
      font-weight: 550; /* a bold one would move the others */
    }
    .tab span {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .tab .title {
      flex: 0 1 auto;
    }
    .tab .group-name {
      flex: 0 100000 auto; /* it goes before the title does. With less the title loses a letter */
      min-width: 2em;
    }
    .tab .icon {
      width: 14px;
      height: 14px;
    }
    .tab .spinner {
      width: 14px;
      height: 14px;
    }
    a.tab .spinner {
      position: absolute;
      right: 2px;
      width: 10px;
      height: 10px;
    }
    .links {
      width: max-content;
      min-width: 220px;
      max-width: 320px;
      padding: 10px 20px;
    }
    .links a[aria-current] {
      background: var(--bino-shell-soft);
    }
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
      .tab {
        height: 44px;
      }
    }
  `];

  constructor() {
    super();
    this.entries = [];
    this._tip = null;
    this._rest = [];
    this._resize = new ResizeObserver(this._layout.bind(this));
  }

  render() {
    return html`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${this.tabs ? this._renderTabs() : this._renderGroups(this.entries)}
      </nav>
      ${this.folded && this._tip ? html`<span id="tip" aria-hidden="true" style=${styleMap(this._tip.place)}>${this._tip.title}</span>` : ''}
    `;
  }

  _renderGroups(entries) {
    return groupsOf(entries).map(group => html`
      <div class="group">
        ${group.title ? html`<h2>${group.title}</h2>` : ''}
        <ul>${group.entries.map(entry => html`<li>${this._renderLink(entry)}</li>`)}</ul>
      </div>`);
  }

  _renderTabs() {
    return html`
      <ul class="tabs">
        ${this._tabGroups().map(group => html`<li>${group.title ? this._renderGroupTab(group) : this._renderLink(group.entries[0], true)}</li>`)}
        <li>${this._renderPopup(this.texts.morePages, nothing, false, false, html`<span>${this.texts.morePages}</span>${icons.down}`, this._renderGroups(this._rest))}</li>
      </ul>`;
  }

  // One for each tab. An entry without a group is a tab of its own.
  _tabGroups() {
    return groupsOf(this.entries).flatMap(function(group) {
      return group.title ? [group] : group.entries.map(function(entry) { return { entries: [entry] }; });
    });
  }

  _renderGroupTab(group) {
    var current = group.entries.includes(this.current) && this.current;
    var text = current ? group.title + ': ' + current.title : group.title;
    var loads = !!current && this.loading;
    return this._renderPopup(group.title, text, !!current, loads, html`
      ${current ? html`<span class="group-name">${group.title}:</span><span class="title">${current.title}</span>` : html`<span class="title">${group.title}</span>`}
      ${loads ? html`<span class="spinner"></span>` : icons.down}`,
      html`<ul>${group.entries.map(entry => html`<li>${this._renderLink(entry)}</li>`)}</ul>`);
  }

  _renderPopup(label, title, isCurrent, loads, text, links) {
    return html`
      <bino-popup .label=${label}>
        <button slot="button" type="button" class="tab" title=${title}
          aria-current=${isCurrent ? 'true' : nothing} aria-busy=${loads ? 'true' : nothing}>${text}</button>
        <div class="links" @click=${this._onLinkClick}>${links}</div>
      </bino-popup>`;
  }

  _onLinkClick(e) {
    if (e.target.closest('a')) e.currentTarget.closest('bino-popup').close();
  }

  _renderLink(entry, isTab) {
    var isCurrent = entry === this.current;
    var loads = isCurrent && this.loading;
    var query = pick(this.query, entry.params || []);
    var show = e => this._showTip(e.currentTarget, entry.title);
    var hide = () => { this._tip = null; };
    return html`
      <a class=${isTab ? 'tab' : nothing} href=${entry.path + (query ? '?' + query : '')}
        aria-current=${isCurrent ? 'page' : nothing} aria-busy=${loads ? 'true' : nothing} title=${isTab ? entry.title : nothing}
        @pointerenter=${show} @pointerleave=${hide} @focus=${show} @blur=${hide}>
        <span class="initials" aria-hidden="true">${initials(entry.title)}</span>
        <span class="title ${this.folded ? 'hidden-text' : ''}">${entry.title}</span>
        ${loads ? html`<span class="spinner"></span>` : ''}
      </a>`;
  }

  firstUpdated() {
    this._resize.observe(this.renderRoot.querySelector('nav'));
  }

  updated() {
    this._layout();
  }

  _layout() {
    if (this.tabs) this._fitTabs();
    this._placeMarker();
  }

  // Hides the tabs that have no room.
  _fitTabs() {
    var list = this.renderRoot.querySelector('.tabs');
    var tabs = Array.from(list.children);
    tabs.forEach(function(tab) { tab.hidden = false; });
    list.style.setProperty('--room', list.clientWidth - tabs.at(-1).offsetWidth - tabGap + 'px');
    var widths = tabs.map(function(tab) { return Math.ceil(tab.getBoundingClientRect().width) + tabGap; });
    var more = tabs.pop();
    var room = list.clientWidth + tabGap - widths.pop();
    var current = tabs.findIndex(function(tab) { return tab.querySelector('.tab[aria-current]'); });
    var isAll = widths.reduce(function(sum, width) { return sum + width; }, 0) <= list.clientWidth + tabGap;
    if (current >= 0) room -= widths[current];
    var isFull = false;
    tabs.forEach(function(tab, i) {
      if (isAll || i === current) return;
      isFull ||= widths[i] > room;
      room -= widths[i];
      tab.hidden = isFull;
    });
    more.hidden = isAll;
    var rest = this._tabGroups().filter(function(_, i) { return tabs[i].hidden; }).flatMap(function(group) { return group.entries; });
    if (rest.length !== this._rest.length || rest.some((entry, i) => entry !== this._rest[i])) this._rest = rest;
    var focused = this.renderRoot.activeElement;
    if (focused && !focused.offsetHeight && mayFocus()) this.focusCurrent();
  }

  // The focus on the current entry, or on the first one. False when there is none.
  focusCurrent() {
    var links = Array.from(this.renderRoot.querySelectorAll('a, .tab')).filter(function(link) { return link.offsetHeight; });
    var link = links.find(function(link) { return link.hasAttribute('aria-current'); }) || links[0];
    link?.focus({ preventScroll: true });
    return !!link;
  }

  _placeMarker() {
    var marker = this.renderRoot.getElementById('marker');
    var link = this.renderRoot.querySelector(this.tabs ? '.tab[aria-current]' : 'a[aria-current]');
    marker.hidden = !link || !link.offsetHeight;
    if (marker.hidden) return;
    marker.style.left = link.offsetLeft + 'px';
    marker.style.top = link.offsetTop + 'px';
    marker.style.width = link.offsetWidth + 'px';
    marker.style.height = link.offsetHeight + 'px';
    marker.offsetTop; // the first place comes without a movement
    marker.classList.add('placed');
  }

  _showTip(link, title) {
    var box = link.getBoundingClientRect();
    this._tip = { title: title, place: { left: box.right + 16 + 'px', top: box.top + box.height / 2 + 'px' } };
  }

  _onKeydown(e) {
    if (e.key === 'Escape') this._tip = null;
  }
}

customElements.define('bino-menu', BinoMenu);
