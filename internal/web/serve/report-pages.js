import { forgetEngineState, hasPlugin, whenDrawn, whenQuiet } from './quiet.js';

/** The #place of a page in the address. The first page has none. */
export function hashOf(at) {
  return at ? '#page=' + (at + 1) : '';
}

/**
 * The pages of a report, a bn-context.
 *
 * In the paged view the reader sees one page. The others stand at the same place,
 * invisible but with their full size, because the engine draws a chart without a
 * size wrong. Until their turn comes they are empty, so that the page in view is
 * there first. The empty ones stay in the report too: the engine counts
 * the pages and takes the paper size from the first one.
 *
 * serve.css knows these classes: bino-paged on the report, bino-current on the
 * page in view, and bino-waits on a page that is not drawn yet. A page with
 * bino-waits is never printed. fit-scale.js looks for bino-drawn, on a page that
 * the engine does not touch any more.
 */
export class ReportPages {
  constructor(report, onDrawn) {
    this.report = report;
    this.paged = false;
    this.at = 0; // the page in view, only in the paged view
    this._pages = Array.from(report.querySelectorAll(':scope > bn-layout-page'));
    this._contents = new Map(); // of the pages that are empty
    this._isMarked = false;
    this._onDrawn = onDrawn;
    forgetEngineState();
  }

  get count() {
    return this._pages.length;
  }

  /** How many pages are not drawn yet. */
  get waiting() {
    return this._pages.filter(isWaiting).length;
  }

  /** The page of a #place: its number, or the name of an element in it. */
  pageOf(hash) {
    var number = /^#page=(\d+)$/.exec(hash);
    if (number) return Math.max(0, Math.min(Number(number[1]), this.count) - 1);
    var name = nameOf(hash);
    var at = name ? this._pages.findIndex((page) => hasPlace(page, name) || hasPlace(this._contents.get(page), name)) : 0;
    return Math.max(0, at);
  }

  /** The page that fills the most of the box, a DOMRect. */
  mostIn(box) {
    var heights = this._pages.map(function(page) {
      var rect = page.getBoundingClientRect();
      return Math.min(rect.bottom, box.bottom) - Math.max(rect.top, box.top);
    });
    return heights.indexOf(Math.max(...heights));
  }

  element(at) {
    return this._pages[at];
  }

  setPaged(paged) {
    this.paged = paged;
    if (this.paged && !this._isMarked) {
      this._isMarked = true;
      this._pages.forEach((page) => {
        page.classList.add('bino-waits');
        if (this.report.ownerDocument === document) return; // it is drawn already
        var content = document.createDocumentFragment();
        content.append(...page.childNodes);
        this._contents.set(page, content);
      });
    }
    this.report.classList.toggle('bino-paged', this.paged);
    delete this.report.dataset.turned;
    if (this.paged) this.show(this.at);
    else this._pages.forEach(this._fill, this);
  }

  show(at) {
    if (at !== this.at) this.report.dataset.turned = at > this.at ? 'on' : 'back';
    this.at = at;
    this._pages.forEach(function(page, i) { page.classList.toggle('bino-current', i === at); });
    this._fill(this._pages[at]);
  }

  /** The engine draws all pages again, drawRest waits for that. They stay in a print. */
  drawAgain() {
    this._pages.forEach(function(page) { page.classList.remove('bino-drawn'); });
  }

  /** Waits for the page in view, until stop or drawRest. */
  drawCurrent() {
    this.stop();
    this._stop = new AbortController();
    return this._waitFor(this._pages[this.at], this._stop.signal);
  }

  /** Draws what is not drawn yet: the page in view, then the ones next to it. */
  async drawRest() {
    this.stop();
    var stop = this._stop = new AbortController();
    var rest = this._isMarked ? this._pages.filter(function(page) { return !page.classList.contains('bino-drawn'); }) : [];
    while (rest.length && !stop.signal.aborted) {
      var page = rest.reduce((a, b) => this._distance(b) < this._distance(a) ? b : a);
      rest.splice(rest.indexOf(page), 1);
      var isNew = this._fill(page) || page === this._pages[this.at];
      var isDone = this._waitFor(page, stop.signal);
      if (!isNew) continue;
      // The others wait: for a picture that does not come, for 2 s only. The engine
      // says that a tree is done when it draws no other page, see engineWorks.
      if (page === this._pages[this.at] && page.querySelector('bn-tree')) {
        await Promise.race([isDone, new Promise(function(resolve) { setTimeout(resolve, 2000); })]);
      } else {
        await whenQuiet(page, stop.signal);
      }
    }
  }

  /** The pages that are not drawn yet stay as they are until the next drawRest. */
  stop() {
    this._stop?.abort();
  }

  async _waitFor(page, signal, isLater) {
    // A plugin can move its picture for ever.
    var isDrawn = await whenDrawn(page, signal, isLater) || hasPlugin(page);
    if (signal.aborted) return;
    page.classList.remove('bino-waits');
    page.classList.toggle('bino-drawn', isDrawn);
    this._onDrawn();
    if (!isDrawn) this._waitFor(page, signal, true);
  }

  // The next page comes before the one before.
  _distance(page) {
    var steps = this._pages.indexOf(page) - this.at;
    return steps < 0 ? -steps + 0.5 : steps;
  }

  _fill(page) {
    var content = this._contents.get(page);
    if (!content) return false;
    this._contents.delete(page);
    page.append(content);
    return true;
  }
}

function isWaiting(page) {
  return page.classList.contains('bino-waits');
}

function nameOf(hash) {
  try {
    return decodeURIComponent(hash.slice(1));
  } catch {
    return ''; // a % that is no code
  }
}

// If root has the element with the name. The HTML of a text stands in an
// attribute, also after the engine has drawn it.
function hasPlace(root, name) {
  if (!root) return false;
  var selector = '[id="' + CSS.escape(name) + '"]';
  return !!root.querySelector(selector) || Array.from(root.querySelectorAll('bn-text[value]')).some(function(text) {
    var template = document.createElement('template');
    template.innerHTML = text.getAttribute('value');
    return !!template.content.querySelector(selector);
  });
}
