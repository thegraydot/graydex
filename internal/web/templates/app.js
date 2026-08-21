// graydex web view
//
// A dependency-free single-page script. The collection data is injected as the
// global DATA constant in the surrounding page before this script runs. The
// code is grouped by concern: state, bootstrap, filtering, sorting, then the
// render pipeline (controls, table, cards, cells) and pagination.

// Constants and per-collection state

const PAGE_SIZE = 50;
const state = {};

function initState(col) {
  state[col.name] = {
    query: '',
    columnFilters: {}, // { key: string }
    sortCol: null,
    sortDir: 'asc',
    page: 1,
    view: 'table',
  };
}

// Bootstrap and tab switching

function init() {
  const tabs = document.getElementById('tabs');
  const main = document.getElementById('main');

  DATA.forEach((col, i) => {
    initState(col);

    // Tab button
    const btn = document.createElement('button');
    btn.className = 'tab-btn' + (i === 0 ? ' active' : '');
    btn.textContent = col.display_name;
    btn.dataset.name = col.name;
    btn.addEventListener('click', () => switchTab(col.name));
    tabs.appendChild(btn);

    // Collection container
    const div = document.createElement('div');
    div.className = 'collection' + (i === 0 ? ' active' : '');
    div.id = 'col-' + col.name;
    main.appendChild(div);
  });

  // Render first
  if (DATA.length > 0) render(DATA[0].name);
}

function switchTab(name) {
  document
    .querySelectorAll('.tab-btn')
    .forEach((b) => b.classList.toggle('active', b.dataset.name === name));
  document
    .querySelectorAll('.collection')
    .forEach((d) => d.classList.toggle('active', d.id === 'col-' + name));
  render(name);
}

// Data access

function getCollection(name) {
  return DATA.find((c) => c.name === name);
}

// Search and filtering

function applyFilters(col, rows) {
  const s = state[col.name];

  // Global search
  if (s.query) {
    const q = s.query.toLowerCase();
    rows = rows.filter((row) =>
      Object.values(row).some(
        (v) => v !== null && v !== undefined && String(v).toLowerCase().includes(q),
      ),
    );
  }

  // Per-column filters
  for (const [key, val] of Object.entries(s.columnFilters)) {
    if (!val) continue;
    const v = val.toLowerCase();
    rows = rows.filter((row) => {
      const cell = row[key];
      return cell !== null && cell !== undefined && String(cell).toLowerCase().includes(v);
    });
  }

  return rows;
}

function hasActiveFilters(name) {
  const s = state[name];
  if (s.query) return true;
  return Object.values(s.columnFilters).some((v) => v);
}

// Sorting

function sortRows(rows, col, dir) {
  if (!col) return rows;
  return [...rows].sort((a, b) => {
    const av = a[col] ?? '';
    const bv = b[col] ?? '';
    if (av < bv) return dir === 'asc' ? -1 : 1;
    if (av > bv) return dir === 'asc' ? 1 : -1;
    return 0;
  });
}

function handleSort(name, key) {
  const s = state[name];
  if (s.sortCol === key) {
    s.sortDir = s.sortDir === 'asc' ? 'desc' : 'asc';
  } else {
    s.sortCol = key;
    s.sortDir = 'asc';
  }
  s.page = 1;
  render(name);
}

// Render pipeline: orchestration

function render(name) {
  const col = getCollection(name);
  const s = state[name];
  const div = document.getElementById('col-' + name);

  let rows = applyFilters(col, col.rows);
  rows = sortRows(rows, s.sortCol, s.sortDir);

  const total = rows.length;
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));
  if (s.page > totalPages) s.page = totalPages;
  const pageRows = rows.slice((s.page - 1) * PAGE_SIZE, s.page * PAGE_SIZE);

  div.innerHTML = '';
  div.appendChild(buildControls(name, col, total));

  if (col.rows.length === 0) {
    const empty = document.createElement('div');
    empty.className = 'empty-state';
    empty.textContent = 'No items in this collection.';
    div.appendChild(empty);
  } else if (total === 0) {
    const empty = document.createElement('div');
    empty.className = 'empty-state';
    empty.textContent = 'No items match the current filters.';
    div.appendChild(empty);
  } else if (s.view === 'table') {
    div.appendChild(buildTable(name, col, pageRows));
  } else {
    div.appendChild(buildCards(col, pageRows));
  }

  if (total > 0) div.appendChild(buildPagination(name, s.page, totalPages));
}

// Render pipeline: controls bar

function buildControls(name, col, total) {
  const s = state[name];
  const wrap = document.createElement('div');
  wrap.className = 'controls';

  // Global search
  const sw = document.createElement('div');
  sw.className = 'search-wrap';
  const input = document.createElement('input');
  input.type = 'text';
  input.placeholder = 'search all...';
  input.value = s.query;
  input.addEventListener('input', (e) => {
    s.query = e.target.value;
    s.page = 1;
    render(name);
  });
  sw.appendChild(input);
  wrap.appendChild(sw);

  // Clear filters button (only when filters active)
  if (hasActiveFilters(name)) {
    const clr = document.createElement('button');
    clr.className = 'clear-btn';
    clr.textContent = 'x clear';
    clr.addEventListener('click', () => {
      s.query = '';
      s.columnFilters = {};
      s.page = 1;
      render(name);
    });
    wrap.appendChild(clr);
  }

  // Item count
  const count = document.createElement('div');
  count.className = 'item-count';
  const shown = document.createElement('strong');
  shown.textContent = String(total);
  count.appendChild(shown);
  count.appendChild(document.createTextNode(' of ' + col.rows.length + ' items'));
  wrap.appendChild(count);

  // View toggle
  const vt = document.createElement('div');
  vt.className = 'view-toggle';

  const tableBtn = document.createElement('button');
  tableBtn.className = 'view-btn' + (s.view === 'table' ? ' active' : '');
  tableBtn.title = 'Table view';
  tableBtn.textContent = 'table';
  tableBtn.addEventListener('click', () => {
    s.view = 'table';
    s.page = 1;
    render(name);
  });

  const cardBtn = document.createElement('button');
  cardBtn.className = 'view-btn' + (s.view === 'card' ? ' active' : '');
  cardBtn.title = 'Card view';
  cardBtn.textContent = 'cards';
  cardBtn.addEventListener('click', () => {
    s.view = 'card';
    s.page = 1;
    render(name);
  });

  vt.appendChild(tableBtn);
  vt.appendChild(cardBtn);
  wrap.appendChild(vt);

  return wrap;
}

// Render pipeline: table view

function buildTable(name, col, pageRows) {
  const s = state[name];
  const wrap = document.createElement('div');
  wrap.className = 'table-wrap';

  const table = document.createElement('table');
  const thead = document.createElement('thead');

  // Header row (sort)
  const headerRow = document.createElement('tr');
  headerRow.className = 'header-row';

  col.columns.forEach((c) => {
    const th = document.createElement('th');
    th.textContent = c.label;
    th.dataset.col = c.key;
    if (s.sortCol === c.key) th.classList.add('sort-' + s.sortDir);
    th.addEventListener('click', () => handleSort(name, c.key));
    headerRow.appendChild(th);
  });

  // Filter row
  const filterRow = document.createElement('tr');
  filterRow.className = 'filter-row';

  col.columns.forEach((c) => {
    const th = document.createElement('th');

    if (c.type === 'enum' && c.values && c.values.length > 0) {
      // Dropdown for enum columns
      const sel = document.createElement('select');
      const all = document.createElement('option');
      all.value = '';
      all.textContent = 'all';
      sel.appendChild(all);
      c.values.forEach((v) => {
        const opt = document.createElement('option');
        opt.value = v;
        opt.textContent = v;
        if ((s.columnFilters[c.key] || '') === v) opt.selected = true;
        sel.appendChild(opt);
      });
      sel.value = s.columnFilters[c.key] || '';
      sel.addEventListener('change', (e) => {
        s.columnFilters[c.key] = e.target.value;
        s.page = 1;
        render(name);
      });
      th.appendChild(sel);
    } else {
      // Text input for all other types
      const inp = document.createElement('input');
      inp.type = 'text';
      inp.placeholder = '...';
      inp.value = s.columnFilters[c.key] || '';
      inp.addEventListener('input', (e) => {
        s.columnFilters[c.key] = e.target.value;
        s.page = 1;
        render(name);
      });
      th.appendChild(inp);
    }

    filterRow.appendChild(th);
  });

  thead.appendChild(headerRow);
  thead.appendChild(filterRow);
  table.appendChild(thead);

  // Body
  const tbody = document.createElement('tbody');
  if (pageRows.length === 0) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = col.columns.length;
    td.className = 'nil';
    td.style.textAlign = 'center';
    td.style.padding = '40px';
    td.textContent = 'no results';
    tr.appendChild(td);
    tbody.appendChild(tr);
  } else {
    pageRows.forEach((row) => {
      const tr = document.createElement('tr');
      col.columns.forEach((c) => {
        const td = document.createElement('td');
        const val = row[c.key];
        if (c.key === 'id') td.className = 'id-col';
        td.appendChild(renderCell(c, val));
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
  }

  table.appendChild(tbody);
  wrap.appendChild(table);
  return wrap;
}

// Render pipeline: card view

function buildCards(col, pageRows) {
  const grid = document.createElement('div');
  grid.className = 'card-grid';

  // Determine which columns are "primary" (display=true schema fields)
  // vs universal footer stats
  const footerKeys = ['cost', 'condition', 'quantity'];
  const primaryCols = col.columns.filter(
    (c) =>
      c.key !== 'id' &&
      !footerKeys.includes(c.key) &&
      c.key !== 'tags' &&
      c.key !== 'notes' &&
      c.key !== 'supplier' &&
      c.key !== 'purchased_at',
  );
  const firstCol = primaryCols[0] || col.columns[1] || col.columns[0];
  const secondCol = primaryCols[1] || null;
  const restCols = primaryCols.slice(2);

  pageRows.forEach((row) => {
    const card = document.createElement('div');
    card.className = 'card';

    // Head: ID + first two prominent fields
    const head = document.createElement('div');
    head.className = 'card-head';

    if (row['id'] != null) {
      const idEl = document.createElement('div');
      idEl.className = 'card-id';
      idEl.textContent = '#' + row['id'];
      head.appendChild(idEl);
    }

    if (firstCol) {
      const title = document.createElement('div');
      title.className = 'card-title';
      title.textContent = String(row[firstCol.key] ?? '-');
      head.appendChild(title);
    }

    if (secondCol) {
      const sub = document.createElement('div');
      sub.className = 'card-subtitle';
      sub.appendChild(renderCell(secondCol, row[secondCol.key]));
      head.appendChild(sub);
    }

    card.appendChild(head);

    // Body: remaining schema fields
    if (restCols.length > 0) {
      const fields = document.createElement('div');
      fields.className = 'card-fields';
      restCols.forEach((c) => {
        const val = row[c.key];
        if (val === null || val === undefined || val === '') return;
        const field = document.createElement('div');
        field.className = 'card-field';
        const label = document.createElement('span');
        label.className = 'card-field-label';
        label.textContent = c.label;
        const value = document.createElement('span');
        value.className = 'card-field-value';
        value.appendChild(renderCell(c, val));
        field.appendChild(label);
        field.appendChild(value);
        fields.appendChild(field);
      });
      if (fields.children.length > 0) card.appendChild(fields);
    }

    // Footer: universal stats
    const footer = document.createElement('div');
    footer.className = 'card-footer';

    const stats = [
      { key: 'condition', label: 'Condition' },
      { key: 'cost', label: 'Cost' },
      { key: 'quantity', label: 'Qty' },
    ];

    stats.forEach(({ key, label }) => {
      const val = row[key];
      if (val === null || val === undefined || val === '') return;
      const stat = document.createElement('div');
      stat.className = 'card-stat';
      const sl = document.createElement('div');
      sl.className = 'card-stat-label';
      sl.textContent = label;
      const sv = document.createElement('div');
      sv.className = 'card-stat-value';
      sv.textContent = String(val);
      stat.appendChild(sl);
      stat.appendChild(sv);
      footer.appendChild(stat);
    });

    if (footer.children.length > 0) card.appendChild(footer);

    grid.appendChild(card);
  });

  return grid;
}

// Render pipeline: cell rendering

function renderCell(col, val) {
  if (val === null || val === undefined || val === '') {
    const span = document.createElement('span');
    span.className = 'nil';
    span.textContent = '-';
    return span;
  }

  if (col.type === 'url') {
    const href = safeUrl(val);
    if (!href) {
      const span = document.createElement('span');
      span.textContent = String(val);
      return span;
    }
    const a = document.createElement('a');
    a.href = href;
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    a.textContent = 'link';
    return a;
  }

  if (col.type === 'enum') {
    const span = document.createElement('span');
    span.className = 'badge';
    span.textContent = String(val);
    return span;
  }

  const span = document.createElement('span');
  span.textContent = String(val);
  return span;
}

// safeUrl returns the value only when it parses as an http or https URL.
// Any other scheme (javascript:, data:, file:) returns null so the value is
// rendered as inert text rather than a clickable link.
function safeUrl(val) {
  try {
    const u = new URL(String(val), window.location.href);
    return u.protocol === 'http:' || u.protocol === 'https:' ? u.href : null;
  } catch {
    return null;
  }
}

// Pagination

function buildPagination(name, page, totalPages) {
  const s = state[name];
  const pag = document.createElement('div');
  pag.className = 'pagination';

  if (totalPages <= 1) return pag;

  const prev = document.createElement('button');
  prev.textContent = '< prev';
  prev.disabled = page === 1;
  prev.addEventListener('click', () => {
    s.page--;
    render(name);
  });
  pag.appendChild(prev);

  const info = document.createElement('span');
  info.className = 'page-info';
  info.textContent = page + ' / ' + totalPages;
  pag.appendChild(info);

  const next = document.createElement('button');
  next.textContent = 'next >';
  next.disabled = page === totalPages;
  next.addEventListener('click', () => {
    s.page++;
    render(name);
  });
  pag.appendChild(next);

  return pag;
}

// Start

init();
