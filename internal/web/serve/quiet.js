/**
 * Resolves when report, a bn-context in the page, is drawn: the positions and
 * sizes of all its elements did not change for 60 ms, its first page has a width
 * and nothing in it still loads. It also resolves after 2 s, and when signal is
 * aborted.
 */
export function whenQuiet(report, signal) {
  return new Promise(function(resolve) {
    var start = performance.now();
    var quietSince = start;
    var before = [];

    function look() {
      var now = performance.now();
      var { geometry, loads } = measure(report);
      if (loads || geometry.length !== before.length || geometry.some(function(value, i) { return value !== before[i]; })) {
        before = geometry;
        quietSince = now;
      }
      var page = report.querySelector('bn-layout-page');
      var quiet = now - quietSince >= 60 && (!page || page.offsetWidth > 0);
      if (quiet || now - start >= 2000 || signal?.aborted) {
        resolve();
      } else {
        setTimeout(look, 16); // requestAnimationFrame does not run in a background tab
      }
    }
    look();
  });
}

// The boxes of all elements in 1/100 px, also in shadow roots. They are relative
// to the report, so that a scroll does not count. loads: an image or a component
// of the engine is not there yet. The browser gets the code of some components at
// their first use.
function measure(report) {
  var origin = report.getBoundingClientRect();
  var geometry = [];
  var loads = document.fonts.status === 'loading';
  function walk(root) {
    root.querySelectorAll('*').forEach(function(el) {
      var box = el.getBoundingClientRect();
      geometry.push(Math.round((box.x - origin.x) * 100), Math.round((box.y - origin.y) * 100),
        Math.round(box.width * 100), Math.round(box.height * 100));
      if (el.complete === false || (el.componentOnReady && !el.classList.contains('hydrated'))) loads = true;
      if (el.shadowRoot) walk(el.shadowRoot);
    });
  }
  walk(report);
  return { geometry: geometry, loads: loads };
}
