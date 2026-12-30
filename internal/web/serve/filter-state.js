/**
 * What the address says about the filters of a page. All functions take the
 * query as a string and the parameters as the page data has them.
 */

// The names that a parameter has in the address.
export function namesOf(param) {
  return param.type === 'number_range' ? [param.name, param.name + '_max'] : [param.name];
}

// The part of query with these names, in their order.
export function pick(query, names) {
  var from = new URLSearchParams(query);
  var part = new URLSearchParams();
  names.forEach(function(name) {
    from.getAll(name).forEach(function(value) { part.append(name, value); });
  });
  return part.toString();
}

// The part of query with these names after a change. changes has a list of values
// for a name, or null for a name that goes away.
export function withChanges(names, query, changes) {
  var next = new URLSearchParams(query);
  Object.entries(changes).forEach(function([name, values]) {
    next.delete(name);
    (values || []).forEach(function(value) { next.append(name, value); });
  });
  return pick(next, names);
}

function defaultsOf(param) {
  return (param.multiple ? param.defaults || [] : [param.default ?? '']).filter(Boolean);
}

// The values that the page uses for a query. They are empty when nothing is
// chosen.
export function valuesOf(param, query) {
  var sent = new URLSearchParams(query).getAll(param.name);
  if (!param.multiple) sent = sent.slice(0, 1);
  var values = sent.filter(Boolean);
  if (!values.length && !(sent.length && param.allowEmpty)) values = defaultsOf(param);
  return [...new Set(values)];
}

export function maxOf(param, query) {
  return new URLSearchParams(query).get(param.name + '_max') || '';
}

export function isMissing(param, query) {
  return param.required && !valuesOf(param, query).length;
}

// Two sliders need both ends. Without them a range has two fields.
export function hasSliders(param) {
  return param.type === 'number_range' && param.options?.min !== undefined && param.options?.max !== undefined;
}

// Where the two sliders stand, also for a value that the server refused.
export function positions(param, min, max) {
  var { min: first, max: last } = param.options;
  var position = function(text, end) {
    var number = parseFloat(text);
    return isNaN(number) ? end : Math.min(Math.max(number, first), last);
  };
  return [position(min, first), position(max, last)];
}

// The options of a select, with the chosen values that are not in the list.
export function itemsOf(param, values, texts) {
  var items = (param.options?.items || []).filter(function(item) { return item.value || !param.multiple; });
  var unlisted = values.filter(function(value) { return !items.some(function(item) { return item.value === value; }); });
  return unlisted.map(function(value) {
    return { value: value, label: value + (param.optionsFailed ? '' : ' (' + texts.notListed + ')') };
  }).concat(items.map(function(item) { return { value: item.value, label: item.label || item.value }; }));
}

export function labelOf(param) {
  return param.label || param.name;
}

// The values of a filter as text for the reader.
export function describe(param, values, max, texts) {
  var ends = [values[0] || '', max];
  if (hasSliders(param)) ends = positions(param, ...ends).map(String);
  if (param.type === 'number_range') {
    var [from, to] = ends.map(texts.number);
    if (!from && !to) return texts.empty;
    return !to ? texts.from + ' ' + from : from ? from + ' ' + texts.to + ' ' + to : texts.to + ' ' + to;
  }
  if (param.type === 'select') {
    var items = itemsOf(param, values, texts);
    if (!values.length) return items.find(function(item) { return !item.value; })?.label || texts.none;
    return values.map(function(value) { return items.find(function(item) { return item.value === value; }).label; }).join(', ');
  }
  if (!values.length) return texts.empty;
  if (param.type === 'number') return texts.number(values[0]);
  var date = param.type === 'date' ? new Date(values[0] + 'T00:00') : param.type === 'date_time' ? new Date(values[0]) : NaN;
  // For a 30 February the browser takes the 2 March.
  if (isNaN(date) || new Date(values[0].slice(0, 10)).getUTCDate() !== Number(values[0].slice(8, 10))) return values[0];
  return date.toLocaleString(texts.locale, param.type === 'date' ? { dateStyle: 'medium' } : { dateStyle: 'medium', timeStyle: 'short' });
}

function isDefault(param, query) {
  var [shown, standard] = [query, ''].map(function(query) {
    var values = valuesOf(param, query);
    if (param.type !== 'number_range') return values.sort();
    var ends = [values[0] || '', maxOf(param, query)];
    return hasSliders(param) ? positions(param, ...ends) : ends;
  });
  return shown.join('\n') === standard.join('\n');
}

var maxChips = 3; // of one filter

// The filters that differ from their default, as short texts. param is the name
// of the filter. changes is what takes the text away, a required filter without a
// default has none.
export function chipsOf(params, query, fixed, texts) {
  return params.filter(function(param) { return !fixed[param.name] && !isDefault(param, query); }).flatMap(function(param) {
    var values = valuesOf(param, query);
    var label = labelOf(param) + ': ';
    var gone = Object.fromEntries(namesOf(param).map(function(name) { return [name, null]; }));
    var canGo = !param.required;
    if (param.type !== 'select' || !values.length || values.length > maxChips) {
      var text = label + (values.length > maxChips ? texts.chosen(values.length) : describe(param, values, maxOf(param, query), texts));
      return [{ param: param.name, text: text, name: text, changes: canGo ? gone : null }];
    }
    // Without the last value of a list its default would come back. An empty value stops that.
    if (param.multiple && param.allowEmpty && defaultsOf(param).length) gone = { [param.name]: [''] };
    return values.map(function(value) {
      var text = describe(param, [value], '', texts);
      var others = values.filter(function(other) { return other !== value; });
      return { param: param.name, text: text, name: label + text, changes: others.length ? { [param.name]: others } : canGo ? gone : null };
    });
  });
}

// The changes that bring the defaults back. A required filter without a default
// keeps its value, and so does a fixed one.
export function resetChanges(params, fixed) {
  var names = params.filter(function(param) { return !param.required && !fixed[param.name]; }).flatMap(namesOf);
  return Object.fromEntries(names.map(function(name) { return [name, null]; }));
}
