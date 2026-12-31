// The element with the focus, also in a shadow root.
export function focusedElement() {
  var el = document.activeElement;
  while (el?.shadowRoot?.activeElement) el = el.shadowRoot.activeElement;
  return el;
}

// In a frame, focus() would take the focus from the page around it.
export function mayFocus() {
  return window.parent === window || document.hasFocus();
}

// The first element in root that Tab stops at, also in a shadow root.
export function firstControl(root) {
  for (var el of root.querySelectorAll('*')) {
    if (el.matches('a[href], button, input') && el.tabIndex >= 0) return el;
    var inside = el.shadowRoot && firstControl(el.shadowRoot);
    if (inside) return inside;
  }
  return null;
}
