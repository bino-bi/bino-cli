/**
 * Fit-to-width page scaling for the serve viewer.
 *
 * Report pages (bn-layout-page) are fixed-size boxes (e.g. 1024px XGA). The
 * scaler measures each page and writes --bino-fit-scale/-w/-h as inline
 * custom properties; serve.css applies the transform + margin compensation.
 * Scale is capped at 1 (no upscaling - pinch-zoom covers that). In the paged
 * view a page fits the height too.
 *
 * With largest() above 1 a page of the paged view gets up to that size, but not
 * before it is drawn: when the engine draws, it compares px of the screen with
 * px of the page, and makes some charts and tables smaller in a page that is
 * scaled up. So the page is drawn out of view and without a scale, see bino-draws
 * in serve.css, and the reader sees an empty page of the later size. A change of
 * the scale draws nothing again. A page with bino-scaled gets no larger than it is,
 * the engine has drawn it with a scale. Neither does a page with a Tree or with a
 * component of a plugin: it has no bino-grows, see report-pages.js, and is drawn and
 * scaled as if largest() was 1.
 *
 * offsetWidth/offsetHeight report the layout size, which a transform does
 * not change, so re-applying is idempotent.
 *
 * Invariant: a change of the report adds and removes a bn-context without
 * firing the ResizeObservers - every such place in serve-app.js must call
 * rebind(). Both reports are scaled while they are in the page together.
 */
export function createFitScaler(outlet, largest) {
  var pending = false;
  var textTimer = 0;

  // setTimeout instead of requestAnimationFrame: rAF is throttled to a halt
  // in occluded/background tabs, which would leave pages unscaled after a
  // rotation or window resize until the tab repaints.
  function schedule() {
    if (!pending) {
      pending = true;
      setTimeout(function() {
        pending = false;
        if (!apply().length) return;
        // While the sidebar folds, the scale changes in each frame.
        clearTimeout(textTimer);
        textTimer = setTimeout(function() {
          document.querySelectorAll('bn-context').forEach(layOutTexts);
        }, 150);
      }, 0);
    }
  }

  // Returns the reports that have another scale now.
  function apply() {
    return Array.from(document.querySelectorAll('bn-context')).filter(scale);
  }

  // Chrome paints the texts of an SVG with the old scale at wrong places, until
  // it lays them out again. A property that text inherits makes it do that.
  function layOutTexts(ctx) {
    ctx.style.textRendering = 'geometricPrecision';
    ctx.offsetWidth;
    ctx.style.textRendering = '';
  }

  function scale(ctx) {
    var cs = getComputedStyle(ctx);
    var avail = ctx.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
    if (avail <= 0) return false;
    var isPaged = ctx.classList.contains('bino-paged');
    var availHeight = ctx.clientHeight - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom);
    var pages = ctx.querySelectorAll(':scope > bn-layout-page');
    var isNew = false;
    var isFirst = false;
    pages.forEach(function(page) {
      var pw = page.offsetWidth;
      var ph = page.offsetHeight;
      if (pw <= 0) return;
      var grows = page.classList.contains('bino-grows');
      var isLarge = grows && isPaged && largest() > 1;
      var most = isLarge && !page.classList.contains('bino-scaled') ? largest() : 1;
      var fit = Math.min(most, avail / pw, isPaged ? availHeight / ph : 1);
      var isDrawn = page.classList.contains('bino-drawn');
      var draws = isLarge && !isDrawn && fit !== 1;
      if (!draws && page.classList.contains('bino-draws')) {
        isNew = true;
        if (page.classList.contains('bino-current')) delete ctx.dataset.turned; // it moved in as an empty page
      }
      page.classList.toggle('bino-draws', draws);
      // The engine can draw it wrong, see _drawWell in serve-app.js.
      if (grows && !isLarge && fit !== 1 && !isDrawn) page.classList.add('bino-scaled');
      var before = page.style.getPropertyValue('--bino-fit-scale');
      isNew ||= before !== String(fit);
      isFirst ||= !before;
      page.style.setProperty('--bino-fit-scale', String(fit));
      page.style.setProperty('--bino-fit-w', pw + 'px');
      page.style.setProperty('--bino-fit-h', ph + 'px');
      // The paper has the size of the first page. A little less, so that rounding does not add a sheet.
      var paper = Math.min(pages[0].offsetWidth / pw, pages[0].offsetHeight / ph);
      page.style.setProperty('--bino-print-zoom', String(paper < 1 ? paper * 0.99 : 1));
    });
    if (isFirst) layOutTexts(ctx); // the reader sees the page for the first time
    return isNew;
  }

  // Outlet resize covers window resize, rotation, and sidebar pin/collapse.
  var outletObserver = new ResizeObserver(schedule);
  outletObserver.observe(outlet);

  // Pages are sized late by engine hydration (0 -> 1024px), so observe them too.
  // In the paged view a message above the report takes some of its height.
  var pageObserver = new ResizeObserver(schedule);

  function rebind() {
    pageObserver.disconnect();
    document.querySelectorAll('bn-context > bn-layout-page, bn-context.bino-paged').forEach(function(el) {
      pageObserver.observe(el);
    });
    apply().forEach(layOutTexts); // now, so that no frame shows the report in another size
  }

  return { rebind: rebind, schedule: schedule };
}
