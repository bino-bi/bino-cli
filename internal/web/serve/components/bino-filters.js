import { LitElement, html, css } from 'lit';
import { isMissing, maxOf, namesOf, pick, valuesOf } from '../filter-state.js';
import { base } from './base.js';
import './bino-filter.js';

/**
 * bino-filters: all filters of a route, one below the other or as a row of buttons.
 */
class BinoFilters extends LitElement {
  static properties = {
    params: { type: Array },
    query: { type: String }, // the values that the controls show
    pageQuery: { type: String }, // the values that the server answered to
    invalid: { type: Array }, // the values that it refused
    fixed: { type: Object }, // the values that the host set, by name
    canReset: { type: Boolean },
    inMenu: { type: Boolean }, // all of them are in one popup
    messageEnd: { type: Function }, // for the popups, see bino-popup
    epoch: { type: Number },
    row: { type: Boolean, reflect: true },
    texts: { type: Object },
  };

  static styles = [base, css`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
    :host([row]) {
      display: flex;
      flex-wrap: wrap;
      gap: 8px 10px;
      align-items: center;
    }
    :host([row]) > div {
      display: contents;
    }
    :host([row]) :is(bino-filter, .link) {
      margin-top: 0;
    }
  `];

  render() {
    return html`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(param => html`
          <bino-filter .param=${param} .state=${this._stateOf(param)} .epoch=${this.epoch} .inRow=${this.row} .inMenu=${this.inMenu} .messageEnd=${this.messageEnd} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset ? html`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>` : ''}
    `;
  }

  _stateOf(param) {
    var fixed = this.fixed[param.name];
    if (fixed) return { fixed: true, values: fixed.filter(Boolean), max: this.fixed[param.name + '_max']?.[0] || '' };
    var isUnchanged = pick(this.query, namesOf(param)) === pick(this.pageQuery, namesOf(param));
    return {
      values: valuesOf(param, this.query),
      max: maxOf(param, this.query),
      isSent: !!pick(this.query, namesOf(param)),
      missing: isMissing(param, this.query),
      refused: isUnchanged && this.invalid.find(invalid => invalid.name === param.name)
    };
  }

  _onReset() {
    this.dispatchEvent(new CustomEvent('bino-reset', { bubbles: true, composed: true }));
  }
}

customElements.define('bino-filters', BinoFilters);
