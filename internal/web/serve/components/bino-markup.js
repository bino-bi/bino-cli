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
    line: { type: Boolean, reflect: true }, // all of it in one line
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
    /* A logo with the name next to it, and a small line below the name. */
    :host([place="header"]) {
      font-size: 17px;
      font-weight: 700;
      line-height: 1.2;
    }
    :host([place="header"]) img {
      height: 34px;
    }
    .logo {
      display: flex;
      flex-wrap: wrap;
      gap: 6px 10px;
      align-items: center;
    }
    .logo > span {
      flex: 1 1 90px;
      min-width: 0;
    }
    :host([line]) {
      display: flex;
      flex-wrap: wrap;
      font-size: 13px;
      gap: 4px 16px;
      align-items: center;
    }
    :host([line]) > * {
      flex: none;
      max-width: 100%;
    }
    :host([line]) a {
      padding: 5px 0;
    }
    :host([line]) small {
      display: inline;
      margin-left: 6px;
    }
    :host([line]) :is(ul, ol) {
      display: flex;
      flex-wrap: inherit;
      gap: 4px 16px;
      padding: 0;
      list-style: none;
    }
    :host([line]) :is(ul, ol, blockquote) {
      margin: 0;
    }
    :host([line]) img {
      width: auto;
      max-height: 24px;
    }
    :host([line][place="header"]) {
      flex-wrap: nowrap;
      max-height: 40px;
      font-size: 17px;
      white-space: nowrap;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow: hidden;
    }
    :host([line][place="header"]) > * {
      flex: 0 1 auto;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line][place="header"]) img {
      max-height: none;
    }
    :host([line]) .logo {
      flex-wrap: nowrap;
    }
    :host([line]) .logo > span {
      flex: 0 1 auto;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line]) .logo > :not(span) {
      flex: none;
    }
  `];

  render() {
    return unsafeHTML(this.markup || '');
  }

  updated() {
    if (this.line) this.renderRoot.querySelectorAll('br').forEach(function(br) { br.replaceWith('\u2002'); /* a wide space */ });
    // A name of two lines stays next to the logo, so it needs a box of its own.
    if (this.getAttribute('place') === 'header') this.renderRoot.querySelectorAll('p').forEach(function(line) {
      if (line.childNodes.length < 2 || !line.firstChild.matches?.('img, a:has(> img)')) return;
      var name = document.createElement('span');
      name.append(...[...line.childNodes].slice(1));
      line.append(name);
      line.classList.add('logo');
    });
    this.renderRoot.querySelectorAll('a[href]').forEach(function(link) {
      var address = document.createElement('a'); // a link in an SVG does not have the parts of its address
      address.href = link.getAttribute('href');
      if (!address.protocol.startsWith('http') || address.origin === window.location.origin) return;
      link.setAttribute('target', '_blank');
      link.setAttribute('rel', ((link.getAttribute('rel') || '') + ' noopener').trim());
    });
  }
}

customElements.define('bino-markup', BinoMarkup);
