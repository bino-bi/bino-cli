/**
 * Resolves when report, a bn-context in the page, is drawn: the positions and
 * sizes of all its elements did not change for 60 ms, its first page has a width
 * and nothing in it still loads. It also resolves after 2 s, and when signal is
 * aborted.
 */
export function whenQuiet(report, signal) {
  return new Promise(function(resolve) {
    var look = observe(report);

    function next() {
      var { quiet, time } = look();
      var page = report.querySelector('bn-layout-page');
      if ((quiet >= 60 && (!page || page.offsetWidth > 0)) || time >= 2000 || signal?.aborted) {
        resolve();
      } else {
        setTimeout(next, 16); // requestAnimationFrame does not run in a background tab
      }
    }
    next();
  });
}

/**
 * Like whenQuiet for one page, a bn-layout-page, but only when it is sure: there
 * is no end after 2 s while something loads. After a change of its size the
 * engine waits 80 ms before it draws a chart again, so 60 ms are too short here.
 * An element of a plugin that is still empty gets 10 s, it can be empty on purpose.
 *
 * It resolves to true when nothing moves any more, and to false when it gave up.
 * isStrict: the time in which the browser is busy, with another page for example, does
 * not count, because the engine cannot draw in it.
 * isLater: there is no hurry, so look less often.
 */
export function whenDrawn(page, signal, isStrict, isLater) {
  return new Promise(function(resolve) {
    var look = observe(page);
    var loadedAt = 0;
    var lookedAt = 0;
    var rest = 0;

    function next() {
      var { quiet, time, loads, hasEmpty } = look();
      if (loads || (hasEmpty && time < 10000) || engineAsks(page.parentElement)) loadedAt = time;
      var calm = time - loadedAt;
      rest = quiet && calm ? rest + Math.min(time - lookedAt, isStrict ? 40 : Infinity) : 0;
      lookedAt = time;
      var isDrawn = rest >= 120;
      if (signal.aborted || (page.offsetWidth > 0 && (isDrawn || calm >= 2000))) {
        resolve(isDrawn);
      } else {
        // The engine draws nothing in a background tab, and there are no frames in it.
        setTimeout(function() { requestAnimationFrame(next); }, time < 2000 && !isLater ? 0 : 250);
      }
    }
    next();
  });
}

/** To call before a report comes into the page, so that engineAsks does not see the state of the one before. */
export function forgetEngineState() {
  window.componentRegisterIsRenderedResult = false;
  window.componentRegisterFailures = [];
}

// If the engine still asks the server for data of the report, see loadData in
// serve-app.js. A chart without its data looks ready. The engine only says when
// all its components are done, so all pages wait for that.
function engineAsks(report) {
  return !!report?.querySelector('bn-dataset[src], bn-datasource[src]')
    && !window.componentRegisterIsRenderedResult && !window.componentRegisterFailures?.length;
}

// Returns a function that looks at root again: since when nothing changed in it,
// the time since the first look, both in ms, if something still loads, and if an
// element of a plugin is empty.
function observe(root) {
  var start = performance.now();
  var quietSince = start;
  var before = [];
  return function() {
    var now = performance.now();
    var { geometry, loads, hasEmpty } = measure(root);
    if (loads || geometry.length !== before.length || geometry.some(function(value, i) { return value !== before[i]; })) {
      before = geometry;
      quietSince = now;
    }
    return { quiet: now - quietSince, time: now - start, loads: loads, hasEmpty: hasEmpty };
  };
}

// The boxes of all elements in 1/100 px, also in shadow roots. They are relative
// to root, so that a scroll does not count. loads: an image or a component
// of the engine is not there yet. The browser gets the code of some components at
// their first use.
function measure(root) {
  var origin = root.getBoundingClientRect();
  var geometry = [];
  var loads = document.fonts.status === 'loading';
  var hasEmpty = false;
  function walk(parent) {
    parent.querySelectorAll('*').forEach(function(el) {
      var box = el.getBoundingClientRect();
      geometry.push(Math.round((box.x - origin.x) * 100), Math.round((box.y - origin.y) * 100),
        Math.round(box.width * 100), Math.round(box.height * 100));
      if (el.complete === false || (el.componentOnReady && !el.classList.contains('hydrated'))) loads = true;
      if (isPlugin(el) && !hasContent(el) && !hasContent(el.shadowRoot)) hasEmpty = true;
      if (el.shadowRoot) walk(el.shadowRoot);
    });
  }
  walk(root);
  if (root.shadowRoot) walk(root.shadowRoot);
  return { geometry: geometry, loads: loads, hasEmpty: hasEmpty };
}

/** If a page has a component of a plugin. */
export function hasPlugin(page) {
  return Array.from(page.querySelectorAll('*')).some(isPlugin);
}

function isPlugin(el) {
  return el.localName.includes('-') && !/^(bn|bino)-/.test(el.localName);
}

function hasContent(root) {
  return Array.from(root?.childNodes || []).some(function(node) {
    return node.localName ? !/^(style|script|slot)$/.test(node.localName) : node.nodeType === Node.TEXT_NODE && !!node.data.trim();
  });
}
