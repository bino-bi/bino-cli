import { LitElement, html, css } from 'lit';
import { base } from './base.js';

/**
 * bino-status: what loads now, and a button to stop it when it takes long. It
 * is always in the page, a screen reader only reads changes in a place it knows.
 */
class BinoStatus extends LitElement {
  static properties = {
    text: { type: String },
    late: { type: Boolean },
    texts: { type: Object },
  };

  // Dark in each theme: it stands on the report.
  static styles = [base, css`
    :host {
      display: flex;
      gap: 12px;
      align-items: center;
      font-size: 14px;
      color: #ffffff;
    }
    :host([shown]) {
      padding: 10px 16px;
      border-radius: 12px;
      background: #11161a;
      box-shadow: 0 10px 30px rgb(0 0 0 / 0.35);
      animation: rise 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    @keyframes rise {
      from { opacity: 0; transform: translateY(6px); }
    }
    p {
      margin: 0;
      overflow-wrap: anywhere;
    }
    .spinner {
      border-color: #4a555b;
      border-top-color: #5cdae5;
    }
    button {
      min-height: 30px;
      color: #5cdae5;
      font-weight: 650;
      white-space: nowrap;
    }
    :focus-visible {
      outline-color: #5cdae5;
    }
    @media (prefers-reduced-motion: reduce) {
      :host([shown]) {
        animation: none;
      }
    }
  `];

  render() {
    return html`
      ${this.text ? html`<span class="spinner"></span>` : ''}
      <p role="status" aria-live="polite">${this.text}${this.late ? ' ' + this.texts.late : ''}</p>
      ${this.late ? html`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>` : ''}
    `;
  }

  _onCancel() {
    this.dispatchEvent(new CustomEvent('bino-cancel', { bubbles: true, composed: true }));
  }
}

customElements.define('bino-status', BinoStatus);
