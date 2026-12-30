import { LitElement, html, css, nothing } from 'lit';
import { styleMap } from 'lit/directives/style-map.js';
import { pick } from '../filter-state.js';
import { base } from './base.js';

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
 * bino-menu: the routes of the report as links. The shell handles the click, so
 * a link also opens in a new tab.
 */
class BinoMenu extends LitElement {
  static properties = {
    entries: { type: Array },
    current: { type: Object }, // the entry of the page, or of the one that loads
    loading: { type: Boolean },
    query: { type: String }, // a link takes the filters along that its route has
    folded: { type: Boolean, reflect: true },
    texts: { type: Object },
    _tip: { state: true },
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
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
    }
  `];

  constructor() {
    super();
    this.entries = [];
    this._tip = null;
    this._resize = new ResizeObserver(this._placeMarker.bind(this));
  }

  render() {
    return html`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${groupsOf(this.entries).map(group => html`
          <div class="group">
            ${group.title ? html`<h2>${group.title}</h2>` : ''}
            <ul>${group.entries.map(entry => this._renderEntry(entry))}</ul>
          </div>`)}
      </nav>
      ${this.folded && this._tip ? html`<span id="tip" aria-hidden="true" style=${styleMap(this._tip.place)}>${this._tip.title}</span>` : ''}
    `;
  }

  _renderEntry(entry) {
    var isCurrent = entry === this.current;
    var loads = isCurrent && this.loading;
    var query = pick(this.query, entry.params || []);
    var show = e => this._showTip(e.currentTarget, entry.title);
    var hide = () => { this._tip = null; };
    return html`
      <li>
        <a href=${entry.path + (query ? '?' + query : '')} aria-current=${isCurrent ? 'page' : nothing} aria-busy=${loads ? 'true' : nothing}
          @pointerenter=${show} @pointerleave=${hide} @focus=${show} @blur=${hide}>
          <span class="initials" aria-hidden="true">${initials(entry.title)}</span>
          <span class="title ${this.folded ? 'hidden-text' : ''}">${entry.title}</span>
          ${loads ? html`<span class="spinner"></span>` : ''}
        </a>
      </li>`;
  }

  firstUpdated() {
    this._resize.observe(this.renderRoot.querySelector('nav'));
  }

  updated() {
    this._placeMarker();
  }

  _placeMarker() {
    var marker = this.renderRoot.getElementById('marker');
    var link = this.renderRoot.querySelector('a[aria-current]');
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
