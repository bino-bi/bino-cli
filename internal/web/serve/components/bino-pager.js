import { LitElement, html, css } from 'lit';
import { icons } from '../icons.js';
import { base } from './base.js';

/**
 * bino-pager: which page of the report is in view, and a button to each side.
 * A click sends bino-turn with the number of steps. The box around it belongs to
 * the place where it stands.
 */
class BinoPager extends LitElement {
  static properties = {
    at: { type: Number }, // from 0
    count: { type: Number },
    locked: { type: Boolean }, // another report is on its way
    texts: { type: Object },
  };

  static styles = [base, css`
    :host {
      display: flex;
      gap: 2px;
      align-items: center;
      white-space: nowrap;
    }
    p {
      min-width: 104px;
      margin: 0;
      padding: 0 6px;
      font-weight: 600;
      font-variant-numeric: tabular-nums;
      text-align: center;
    }
  `];

  render() {
    return html`
      ${this._renderButton(-1, icons.previous, this.texts.previousPage, this.at > 0)}
      <p role="status" aria-live="polite">${this.texts.pageOf(this.at + 1, this.count)}</p>
      ${this._renderButton(1, icons.next, this.texts.nextPage, this.at < this.count - 1)}
    `;
  }

  _renderButton(steps, icon, label, isPossible) {
    return html`<button type="button" class="icon-button" title=${label} aria-label=${label}
      aria-disabled=${isPossible && !this.locked ? 'false' : 'true'} @click=${() => this._onClick(steps)}>${icon}</button>`;
  }

  _onClick(steps) {
    this.dispatchEvent(new CustomEvent('bino-turn', { detail: steps, bubbles: true, composed: true }));
  }
}

customElements.define('bino-pager', BinoPager);
