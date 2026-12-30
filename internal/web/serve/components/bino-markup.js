import { LitElement, css } from 'lit';
import { unsafeHTML } from 'lit/directives/unsafe-html.js';
import { base } from './base.js';

/**
 * bino-markup: the header or the footer of the manifest. The author of the
 * report writes it, HTML included, and no value of a request gets into it.
 */
class BinoMarkup extends LitElement {
  static properties = {
    markup: { type: String },
  };

  static styles = [base, css`
    :host {
      display: block;
      font-size: 14px;
      line-height: 1.5;
      overflow-wrap: anywhere;
    }
    p, h1, h2, h3, h4, h5, h6 {
      margin: 0;
      font-size: inherit;
    }
    a {
      padding: 4px 0; /* a larger target, the lines stay where they are */
      color: inherit;
      text-underline-offset: 3px;
    }
    img {
      max-width: 100%;
      vertical-align: middle;
    }
    small {
      display: block;
      font-size: 13px;
      font-weight: 400;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    /* A name with a logo before it, and a small line below the name. */
    :host([place="header"]) {
      font-size: 17px;
      font-weight: 700;
      line-height: 1.2;
    }
    :host([place="header"]) img {
      height: 34px;
    }
    :host([place="header"]) p > img:first-child {
      float: left;
      margin-right: 10px;
    }
    :host([place="header"]) p:has(> img:first-child):not(:has(small, br)) {
      line-height: 34px;
    }
  `];

  render() {
    return unsafeHTML(this.markup || '');
  }

  updated() {
    this.renderRoot.querySelectorAll('a[href]').forEach(function(link) {
      if (!link.protocol.startsWith('http') || link.origin === window.location.origin) return;
      link.target = '_blank';
      link.relList.add('noopener');
    });
  }
}

customElements.define('bino-markup', BinoMarkup);
