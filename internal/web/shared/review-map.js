/**
 * What is where on a captured page: one box per component and one per data
 * point, in CSS px from the top-left corner of the captured element. The
 * review map that `bino build --review-map` writes next to a PNG.
 *
 * Which component and panel a box belongs to is the rule of annotate mode
 * (locate), so a point read from the map names what a click in the preview
 * names.
 */
import { KEY_ATTRIBUTES, POINT_HOSTS, locate, marksSupported } from './annotate.js';
import { waitForSettle } from './layout-capture.js';

export { waitForSettle };

const COMPONENTS = '[data-bino-kind], [data-bino-target-kind], [data-bino-panel]';

/** The kinds whose data points an annotation can name; else it needs a panel. */
const POINT_KINDS = ['ChartTime', 'ChartStructure', 'ChartScatter', 'ChartBubble', 'ChartBullet', 'Table'];

const round = (n) => Math.round(n * 10) / 10;

/** The element and its ancestors, inside out, like a click's composedPath. */
function pathOf(el) {
  const path = [];
  for (let at = el; at; at = at.parentElement || (at.getRootNode() && at.getRootNode().host)) path.push(at);
  return path;
}

/**
 * The component a path is in. One without a name cannot be the target of an
 * annotation, but a person can still say something about it: it has name ''.
 */
function componentAt(path) {
  const found = locate(path);
  if (found) return found;
  const slot = path.find((el) => el.hasAttribute('data-bino-kind'));
  if (!slot) return null;
  const cell = path.slice(0, path.indexOf(slot)).find((el) => el.hasAttribute('data-bino-panel'));
  return { kind: slot.getAttribute('data-bino-kind'), name: '', slot, panel: cell && cell.getAttribute('data-bino-panel') };
}

/**
 * With a limit the engine sums the other rows up in one row it names REST. No
 * row of the data has that name, so the CLI refuses an annotation on it.
 */
const isRest = (host, point) => Number(host.limit) > 0 && Object.values(point).includes('REST');

/** The point fields as an annotation takes them; element is the default part. */
function pointOf(found) {
  const point = {};
  for (const [field] of KEY_ATTRIBUTES) {
    const value = found[field];
    if (value !== undefined && value !== null && value !== '') point[field] = String(value);
  }
  if (found.part && found.part !== 'element') point.part = found.part;
  return point;
}

/**
 * How many elements of a component the annotation layer finds for a point. A
 * mark is drawn only for exactly one. This mirrors matchPoint of the engine: a
 * table point without a scenario means the row, and one without a subCategory
 * never means a thereof row.
 */
export function countMatches(state, point) {
  const rows = state.table && point.scenario === undefined;
  const candidates = (rows ? state.table.rows : state.elements) || [];
  return candidates.filter(({ point: found }) => {
    if (!found || found.part !== (point.part || 'element')) return false;
    if (state.table && point.subCategory === undefined && found.subCategory != null) return false;
    return KEY_ATTRIBUTES.every(([field]) => point[field] === undefined || point[field] === found[field]);
  }).length;
}

/**
 * The centre of a screen box lies inside an element and every cell around it.
 * Measuring ignores clipping: a long table reports the rows its cell cuts off,
 * and their boxes lie on the next component. The annotation layer of the
 * engine draws no mark there, by the same rule. An element without a size has
 * no layout to judge by.
 */
export function isShown(x, y, el) {
  for (let at = el; at && at.localName !== 'bn-layout-page'; at = at.parentElement) {
    const box = at.getBoundingClientRect();
    if (box.width === 0 || box.height === 0) continue;
    if (x < box.left || x > box.right || y < box.top || y > box.bottom) return false;
  }
  return true;
}

/** The part of an element that no cell around it cuts off, null when all of it is. */
function visibleBox(el) {
  let { left, top, right, bottom } = el.getBoundingClientRect();
  for (let at = el.parentElement; at && at.localName !== 'bn-layout-page'; at = at.parentElement) {
    const box = at.getBoundingClientRect();
    if (box.width === 0 || box.height === 0) continue;
    left = Math.max(left, box.left);
    top = Math.max(top, box.top);
    right = Math.min(right, box.right);
    bottom = Math.min(bottom, box.bottom);
  }
  return right > left && bottom > top ? { left, top, right, bottom } : null;
}

/**
 * The annotations of a page with the box of their mark. One without a box was
 * not drawn. An engine that does not name its marks gives none at all.
 */
function marksOf(root, boxAt) {
  const marks = [];
  if (!marksSupported(window)) return marks;
  // the layer is a child of the page: a single component shows the marks that lie on it
  const page = root.closest('bn-layout-page') || root;
  const whole = [...page.querySelectorAll('bn-annotation-layer')].every((layer) => root.contains(layer));
  const area = root.getBoundingClientRect();
  const onImage = (r) => whole || (r.left < area.right && r.right > area.left && r.top < area.bottom && r.bottom > area.top);
  for (const layer of page.querySelectorAll('bn-annotation-layer')) {
    let items = [];
    try { items = JSON.parse(layer.getAttribute('items') || '[]'); } catch (e) { continue; }
    const drawn = [...((layer.shadowRoot && layer.shadowRoot.querySelectorAll('[data-bino-annotation]')) || [])];
    for (const name of new Set(items.map((item) => item.name).filter(Boolean))) {
      // a component that sits on the page twice has the mark twice
      const own = drawn.filter((el) => el.getAttribute('data-bino-annotation') === name)
        .map((el) => el.getBoundingClientRect()).filter((r) => r.width > 0 || r.height > 0);
      if (!own.length && whole) marks.push({ name });
      for (const r of own.filter(onImage)) marks.push({ name, box: boxAt(r.left, r.top, r.width, r.height) });
    }
  }
  return marks;
}

/**
 * The map of one captured element, or null when it is not on the page.
 * @param {string} selector the element the PNG shows.
 * @param {number} maxAreas data point boxes to keep.
 */
export async function captureReviewMap(selector, maxAreas) {
  const root = document.querySelector(selector);
  if (!root) return null;
  const origin = root.getBoundingClientRect();
  const boxAt = (x, y, width, height) => [round(x - origin.left), round(y - origin.top), round(width), round(height)];

  const components = [];
  const indexes = new Map();
  // One entry per place: a component that sits on the page twice has two boxes.
  const componentOf = (found, el) => {
    const panel = found.panel && el.closest('[data-bino-panel]');
    const owner = panel || found.slot;
    if (indexes.has(owner)) return indexes.get(owner);
    // a component that did not fit is in the DOM without a box, or below the edge of its cell
    const seen = visibleBox(owner);
    if (!seen) return -1;
    const left = Math.max(seen.left, origin.left);
    const top = Math.max(seen.top, origin.top);
    const width = Math.min(seen.right, origin.right) - left;
    const height = Math.min(seen.bottom, origin.bottom) - top;
    if (!(width > 0 && height > 0)) return -1;
    const entry = { kind: found.kind, name: found.name, box: boxAt(left, top, width, height) };
    if (found.panel) entry.panel = found.panel;
    indexes.set(owner, components.length);
    components.push(entry);
    return components.length - 1;
  };

  const inside = [...root.querySelectorAll('*')];
  if (root.matches(COMPONENTS)) inside.unshift(root);
  for (const el of inside.filter((e) => e.matches(COMPONENTS))) {
    const found = componentAt(pathOf(el));
    if (found) componentOf(found, el);
  }

  const areas = [];
  let omitted = 0;
  for (const host of inside.filter((e) => POINT_HOSTS.includes(e.localName))) {
    const found = componentAt(pathOf(host));
    if (!found || typeof host.getLayoutState !== 'function') continue;
    const state = await host.getLayoutState({ detail: 'full' }).catch(() => null);
    if (!state) continue;
    const component = componentOf(found, host);
    if (component < 0) continue;
    // a chart without a name in a card: the card is what can be named, and it has no points
    const named = !!found.name && (POINT_KINDS.includes(found.kind) || !!found.panel);
    const at = host.getBoundingClientRect();
    const counts = new Map();
    const cell = (found.panel && host.closest('[data-bino-panel]')) || found.slot;
    // a table row is a target of its own: its point has no scenario
    const rows = (state.table && state.table.rows) || [];
    for (const element of [...(state.elements || []), ...rows]) {
      const rect = element.rect && element.rect.component;
      if (!element.point || !rect || !(rect.width > 0 && rect.height > 0)) continue;
      const point = pointOf(element.point);
      if (!Object.keys(point).length) continue;
      const x = at.left + rect.x + rect.width / 2;
      const y = at.top + rect.y + rect.height / 2;
      if (!isShown(x, y, cell) || x < origin.left || x > origin.right || y < origin.top || y > origin.bottom) continue;
      if (areas.length >= maxAreas) { omitted++; continue; }
      const key = JSON.stringify(point);
      if (!counts.has(key)) counts.set(key, countMatches(state, point));
      const area = { component, box: boxAt(at.left + rect.x, at.top + rect.y, rect.width, rect.height), point };
      // what it shows, so two maps can be compared; a bar has the number, its label the text
      if (Number.isFinite(element.value)) area.value = element.value;
      if (element.text) area.text = String(element.text);
      if (!named || counts.get(key) !== 1 || isRest(host, point)) area.ambiguous = true;
      areas.push(area);
    }
  }
  return { width: round(origin.width), height: round(origin.height), components, areas, omittedAreas: omitted, marks: marksOf(root, boxAt) };
}
