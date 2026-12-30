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
 */
export function whenDrawn(page, signal) {
  return new Promise(function(resolve) {
    var look = observe(page);

    function next() {
      var { quiet, time, loads } = look();
      if (signal.aborted || (!loads && page.offsetWidth > 0 && (quiet >= 120 || time >= 2000))) {
        resolve();
      } else {
        // The engine draws nothing in a background tab, and there are no frames in it.
        setTimeout(function() { requestAnimationFrame(next); }, time < 2000 ? 0 : 250);
      }
    }
    next();
  });
}

// Returns a function that looks at root again: since when nothing changed in it,
// the time since the first look, both in ms, and if something still loads.
function observe(root) {
  var start = performance.now();
  var quietSince = start;
  var before = [];
  return function() {
    var now = performance.now();
    var { geometry, loads } = measure(root);
    if (loads || geometry.length !== before.length || geometry.some(function(value, i) { return value !== before[i]; })) {
      before = geometry;
      quietSince = now;
    }
    return { quiet: now - quietSince, time: now - start, loads: loads };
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
  function walk(parent) {
    parent.querySelectorAll('*').forEach(function(el) {
      var box = el.getBoundingClientRect();
      geometry.push(Math.round((box.x - origin.x) * 100), Math.round((box.y - origin.y) * 100),
        Math.round(box.width * 100), Math.round(box.height * 100));
      if (el.complete === false || (el.componentOnReady && !el.classList.contains('hydrated'))) loads = true;
      if (el.shadowRoot) walk(el.shadowRoot);
    });
  }
  walk(root);
  if (root.shadowRoot) walk(root.shadowRoot);
  return { geometry: geometry, loads: loads };
}
