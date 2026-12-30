import { LitElement, html, css } from 'lit';
import { icons } from '../icons.js';
import { base } from './base.js';

/**
 * bino-chips: the filters that differ from their default, each with a button
 * that takes it away, and Reset for all of them.
 */
class BinoChips extends LitElement {
  static properties = {
    chips: { type: Array }, // see chipsOf
    texts: { type: Object },
  };

  static styles = [base, css`
    :host {
      display: flex;
      gap: 10px;
      align-items: center;
      min-width: 0;
    }
    ul {
      display: flex;
      gap: 6px;
      align-items: center;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow-x: auto;
      scrollbar-width: none;
    }
    li {
      display: inline-flex;
      gap: 4px;
      align-items: center;
      flex: none;
      min-height: 30px;
      padding: 3px 11px;
      border-radius: 99px;
      background: var(--bino-shell-soft);
      font-size: 13px;
      white-space: nowrap;
    }
    li span {
      max-width: 220px;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    li:has(button) {
      padding-right: 3px;
    }
    li button {
      display: grid;
      place-items: center;
      width: 24px;
      height: 24px;
      border-radius: 50%;
    }
    li button:hover {
      background: var(--bino-shell-line);
    }
    li .icon {
      width: 13px;
      height: 13px;
    }
    .link {
      flex: none;
    }
    @media (pointer: coarse) {
      li {
        min-height: 36px;
      }
      li button {
        width: 32px;
        height: 32px;
      }
    }
  `];

  render() {
    if (!this.chips.length) return '';
    return html`
      <ul aria-label=${this.texts.activeFilters} @wheel=${this._onWheel}>
        ${this.chips.map(chip => html`
          <li><span title=${chip.text}>${chip.text}</span>${chip.changes ? html`
            <button type="button" aria-label=${this.texts.remove(chip.name)} @click=${() => this._onRemove(chip)}>${icons.close}</button>` : ''}
          </li>`)}
      </ul>
      ${this.chips.some(chip => chip.changes) ? html`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>` : ''}
    `;
  }

  // The focus stays in the row while there is a button in it.
  willUpdate() {
    this._hadFocus = !!this.renderRoot.activeElement;
  }

  updated() {
    if (this._hadFocus && !this.renderRoot.activeElement) [...this.renderRoot.querySelectorAll('li button')].at(-1)?.focus();
  }

  // The wheel of a mouse turns only up and down.
  _onWheel(e) {
    var row = e.currentTarget;
    var before = row.scrollLeft;
    row.scrollLeft += e.deltaY;
    if (row.scrollLeft !== before) e.preventDefault();
  }

  _onRemove(chip) {
    this.dispatchEvent(new CustomEvent('bino-change', { detail: { changes: chip.changes, wait: 0 }, bubbles: true, composed: true }));
  }

  _onReset() {
    this.dispatchEvent(new CustomEvent('bino-reset', { bubbles: true, composed: true }));
  }
}

customElements.define('bino-chips', BinoChips);
