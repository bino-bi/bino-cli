import { LitElement, html, css } from 'lit';
import { firstControl, focusedElement, mayFocus } from '../focus.js';
import { base } from './base.js';

var gap = 8;

/**
 * bino-popup: a button that opens a box next to it, for the element with
 * slot="button" and the one after it. The box is below the button, or above it
 * when there is more room, and always inside the window. toggle is sent when it
 * opens or closes. dock: the button is in the dock at the bottom of the window.
 */
class BinoPopup extends LitElement {
  static properties = {
    open: { type: Boolean, reflect: true },
    label: { type: String },
    dock: { type: Boolean, reflect: true },
    messageEnd: { type: Function }, // says where the messages at the top of the window end, a box above the button stays below them
  };

  static styles = [base, css`
    :host {
      display: block;
    }
    #box {
      position: fixed;
      z-index: 1;
      display: flex;
      flex-direction: column;
      overflow: hidden;
      border: 1px solid var(--bino-shell-line);
      border-radius: 12px;
      background: var(--bino-shell-background);
      box-shadow: 0 12px 34px rgb(0 0 0 / 0.22);
      animation: grow 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    :host([dock]) #box {
      width: 330px;
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
    }
    #box:focus-visible {
      outline: none; /* the box itself has the focus only when it opens */
    }
    @keyframes grow {
      from { opacity: 0; transform: scale(0.9); }
    }
    #box ::slotted(*) {
      position: relative; /* a hidden text scrolls with it */
      min-height: 0;
      overflow: hidden auto;
      overscroll-behavior: contain;
    }
    @media (prefers-reduced-motion: reduce) {
      #box {
        animation: none;
      }
    }
  `];

  constructor() {
    super();
    this.open = false;
    this._follow = this._follow.bind(this);
    this._onPointerdown = this._onPointerdown.bind(this);
    this.addEventListener('keydown', this._onKeydown);
    this.addEventListener('focusout', this._onFocusout);
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    this._setOpen(false);
  }

  render() {
    return html`
      <slot name="button" @click=${this._onClick}></slot>
      <div id="box" role="dialog" aria-label=${this.label} tabindex="-1" ?hidden=${!this.open}><slot></slot></div>`;
  }

  get _button() {
    return this.querySelector(':scope > [slot="button"]');
  }

  updated() {
    this._button.setAttribute('aria-haspopup', 'dialog');
    this._button.setAttribute('aria-expanded', this.open ? 'true' : 'false');
    if (this.open) this._place();
  }

  _setOpen(open) {
    if (this.open === open) return;
    this.open = open;
    document[open ? 'addEventListener' : 'removeEventListener']('pointerdown', this._onPointerdown, true);
    if (open) this._frame = requestAnimationFrame(this._follow);
    else cancelAnimationFrame(this._frame);
    this.dispatchEvent(new CustomEvent('toggle'));
  }

  // The focus goes from the box to the button, and with it a field sends its value.
  close() {
    if (this.open && this._hasFocus() && mayFocus()) this._button.focus();
    this._setOpen(false);
  }

  _hasFocus() {
    for (var el = focusedElement(); el; el = el.parentNode || el.host) {
      if (el === this) return true;
    }
    return false;
  }

  async _onClick() {
    if (this.open) {
      this.close();
      return;
    }
    this._setOpen(true);
    await new Promise(function(resolve) { setTimeout(resolve, 0); }); // the box is drawn
    if (!this.open) return;
    // On a touch screen the focus in a field brings the keyboard up, over the box.
    var isTouch = window.matchMedia('(pointer: coarse)').matches;
    var content = this.querySelector(':scope > :not([slot])');
    ((!isTouch && firstControl(content.shadowRoot || content)) || this.renderRoot.getElementById('box')).focus();
  }

  // What stands before the button can move it at any time, and no event says so.
  _follow() {
    this._frame = requestAnimationFrame(this._follow);
    this._place();
  }

  _place() {
    var button = this._button.getBoundingClientRect();
    if (!button.width) { // it went out of view
      this._setOpen(false);
      return;
    }
    var box = this.renderRoot.getElementById('box');
    var toButton = this.dock ? 17 : gap; // 10 from the edge of the dock
    var below = window.innerHeight - button.bottom - toButton - gap;
    var above = button.top - toButton - gap;
    if (this.messageEnd) above = Math.max(above - this.messageEnd(), Math.min(above, 130)); // a low window has no room for both
    var isBelow = below >= Math.min(300, above);
    box.style.minWidth = button.width + 'px';
    box.style.maxWidth = window.innerWidth - 2 * gap + 'px';
    var left = Math.max(gap, Math.min(button.left, window.innerWidth - box.offsetWidth - gap));
    Object.assign(box.style, {
      left: left + 'px',
      maxHeight: Math.min(isBelow ? below : above, this.dock ? Infinity : 480) + 'px',
      top: isBelow ? button.bottom + toButton + 'px' : 'auto',
      bottom: isBelow ? 'auto' : window.innerHeight - button.top + toButton + 'px',
      transformOrigin: button.left + button.width / 2 - left + 'px ' + (isBelow ? '0' : '100%') // it grows out of the button
    });
  }

  _onPointerdown(e) {
    if (!e.composedPath().includes(this)) this.close();
  }

  _onFocusout(e) {
    if (e.relatedTarget && !this.contains(e.relatedTarget)) this._setOpen(false);
  }

  _onKeydown(e) {
    if (!this.open || e.key !== 'Escape') return;
    e.stopPropagation(); // what is around it stays open
    this.close();
  }
}

customElements.define('bino-popup', BinoPopup);
