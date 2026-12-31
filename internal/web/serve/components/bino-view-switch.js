import { LitElement, html, css } from 'lit';
import { icons } from '../icons.js';
import { base } from './base.js';

var views = ['fluent', 'paged'];

/**
 * bino-view-switch: all pages below each other, or one at a time. A click sends
 * bino-view with the name of the view.
 */
class BinoViewSwitch extends LitElement {
  static properties = {
    view: { type: String },
    small: { type: Boolean }, // only the icons
    texts: { type: Object },
  };

  static styles = [base, css`
    div {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: minmax(0, 1fr);
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
      font-size: 13px;
    }
    button {
      position: relative;
      display: flex;
      flex-wrap: wrap; /* without room the name goes below the icon, out of view */
      gap: 0 6px;
      justify-content: center;
      height: 32px;
      padding: 0 10px;
      overflow: hidden;
      line-height: 32px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    button .icon {
      height: inherit;
    }
    .tight span {
      flex-basis: 100%;
    }
    button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / 2);
      width: calc((100% - 4px) / 2);
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide), scale var(--bino-shell-glide);
    }
    @media (prefers-reduced-motion: no-preference) {
      div:active .marker {
        scale: 0.94 0.84;
      }
    }
    @media (pointer: coarse) {
      button {
        min-width: 44px;
        height: 44px;
        line-height: 44px;
      }
    }
  `];

  render() {
    return html`
      <div role="group" aria-label=${this.texts.view} style="--at: ${views.indexOf(this.view)}">
        <span class="marker"></span>
        ${views.map(view => html`<button type="button" value=${view} title=${this.texts.views[view].label} aria-label=${this.texts.views[view].label}
          aria-pressed=${view === this.view ? 'true' : 'false'} @click=${() => this._onClick(view)}>${icons[view]}${this.small ? '' : html`<span>${this.texts.views[view].name}</span>`}</button>`)}
      </div>
    `;
  }

  firstUpdated() {
    new ResizeObserver(() => this._hideNames()).observe(this);
  }

  // When one name has no room, the other one goes too.
  _hideNames() {
    var group = this.renderRoot.querySelector('div');
    group.classList.remove('tight');
    var names = Array.from(group.querySelectorAll('button span'));
    group.classList.toggle('tight', names.some(name => name.offsetTop >= name.parentElement.clientHeight));
  }

  // The marker gets flat on its way.
  updated(changed) {
    this._hideNames();
    if (!changed.get('view') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    this.renderRoot.querySelector('.marker').animate([{ scale: '1 1' }, { scale: '1.14 0.78', offset: 0.4 }, { scale: '1 1' }], { duration: 280, easing: 'ease-out' });
  }

  _onClick(view) {
    if (view !== this.view) this.dispatchEvent(new CustomEvent('bino-view', { detail: view, bubbles: true, composed: true }));
  }
}

customElements.define('bino-view-switch', BinoViewSwitch);
