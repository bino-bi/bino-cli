/**
 * A press of the pointer takes the focus from a field, and what the field does
 * then can move the page under the pointer. The browser sends no click when the
 * element is not there any more at the release.
 */
var isPressed = false;
var waiting = [];
var timer;

function release() {
  clearTimeout(timer);
  isPressed = false;
  waiting.splice(0).forEach(function(fn) { fn(); });
}

window.addEventListener('pointerdown', function(e) {
  clearTimeout(timer);
  isPressed = e.button === 0;
}, true);
window.addEventListener('click', release, true); // before the element gets it
window.addEventListener('pointerup', function() { timer = setTimeout(release, 100); }, true); // no click came
// The browser can keep the release for itself.
window.addEventListener('pointercancel', release, true);
window.addEventListener('contextmenu', release, true);
window.addEventListener('blur', release);

// Calls fn now, or as soon as the click that has begun has found its element.
export function onceClicked(fn) {
  if (isPressed) waiting.push(fn);
  else fn();
}
