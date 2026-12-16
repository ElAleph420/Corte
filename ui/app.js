'use strict';
const $ = (q) => document.querySelector(q);
const root = $('#root'),
  modal = $('#modal'),
  bar = $('#bar'),
  alertBox = $('#alert');
const typeIcons = ['AudioLines', 'Gamepad2', 'Smartphone'];
const I = (n, s = 18) =>
  '<svg class="ico ico-' +
  n +
  '" width="' +
  s +
  '" height="' +
  s +
  '" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
  icons[n] +
  '</svg>';
const esc = (x) =>
  String(x).replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  );
const pad = (x) => String(Math.floor(x)).padStart(2, '0');
const clock = (ms) => {
  let s = Math.floor(ms / 1000);
  return pad(s / 3600) + ':' + pad((s / 60) % 60) + ':' + pad(s % 60);
};
const money = (n) => (n / 100).toLocaleString('es-ES', { style: 'currency', currency: 'EUR' });
const total = (p) => p.Steps.reduce((s, f) => s + f.Ms, 0);
const idx = (p) => p.Steps.filter((f) => f.Result).length;
const closed = (p) => !!p.Seconds;
const running = (p) => p.Status === 'En producción';
const dead = (p) => p.Status === 'Abandonado';
let S,
  selected = '',
  query = '',
  kind = '',
  filter = '',
  busy = false,
  reading = false,
  serial = 0,
  dlgRev,
  dlgID,
  toastTime,
  off = false;
let artCache = new Map();
const pic = (k) => {
  if (!artCache.has(k)) artCache.set(k, art(k));
  return artCache.get(k);
};
const projects = () => S.Book.Projects;
const current = () => projects().find((x) => x.ID === selected);
const focusProject = () => projects().find(running);
const key = location.hash.slice(1);
function toast(t) {
  const e = $('#toast');
  e.textContent = t;
  e.classList.add('show');
  clearTimeout(toastTime);
  toastTime = setTimeout(() => e.classList.remove('show'), 3700);
}
function button(a, label, icon = '', cls = '', value = '', title = '') {
  return (
    '<button type="button" class="' +
    cls +
    '" data-act="' +
    a +
    '" data-val="' +
    esc(value) +
    '" ' +
    (title ? 'aria-label="' + esc(title) + '" title="' + esc(title) + '"' : '') +
    '>' +
    (icon ? I(icon) : '') +
    label +
    '</button>'
  );
}
function tiny(a, icon, title, value = '') {
  return button(a, '', icon, 'bare square', value, title);
}
function status(p) {
  return '<span class="status st' + S.Statuses.indexOf(p.Status) + '"><i></i>' + p.Status + '</span>';
}
function timer(p, n = -1) {
  return (
    '<span class="mono" data-id="' +
    p.ID +
    '" data-t="' +
    n +
    '">' +
    clock(n < 0 ? total(p) : p.Steps[n].Ms) +
    '</span>'
  );
}
function shortType(k) {
  return ['Musical', 'Gaming', 'Corto'][k];
}
function type(k) {
  return (
    '<span class="type" style="--type:' + colors[k] + '">' + I(typeIcons[k], 17) + S.Types[k] + '</span>'
  );
}
async function request(payload) {
  let res;
  try {
    res = await fetch('/api', {
      method: 'POST',
      headers: { 'X-Corte': key, 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
      signal: AbortSignal.timeout(10000),
    });
  } catch {
    throw Error('Conexión perdida. Abre Corte desde el escritorio o la bandeja de Windows.');
  }
  if (!res.ok) throw Error((await res.text()).trim());
  return res.json();
}
function trouble(msg) {
  if (modal.open) $('#problem').textContent = msg;
  else toast(msg);
}
async function change(Op, args = {}, message = '', success) {
  if (busy) return;
  busy = true;
  serial++;
  try {
    const result = await request({
      Op,
      ID: modal.open ? dlgID : selected,
      Rev: modal.open ? dlgRev : S.Rev,
      ...args,
    });
    if (Op === 'export') {
      download(result, 'Corte-' + new Date().toISOString().slice(0, 10) + '.json');
      toast('Copia guardada');
      return;
    }
    S = result;
    if (modal.open) modal.close();
    if (['create', 'restore', 'delete'].includes(Op)) {
      selected = '';
      query = filter = kind = '';
      if (Op === 'create') selected = projects()[0].ID;
    }
    render();
    if (Op === 'create' && $('#items')) $('#items').scrollTop = 0;
    if (['create', 'finish', 'start'].includes(Op) && innerWidth < 830) $('#detail')?.scrollIntoView();
    if (message) toast(message);
    if (success) success();
  } catch (e) {
    trouble(e.message);
  } finally {
    busy = false;
  }
}
function download(data, name) {
  const link = document.createElement('a');
  link.href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 30000);
}
async function refresh() {
  if (busy || reading) return;
  const at = serial;
  reading = true;
  try {
    const s = await request({ Op: 'state' });
    if (at !== serial) return;
    const redraw = !S || S.Rev !== s.Rev || off,
      headerChanged = S && S.Resolve !== s.Resolve;
    if (
      modal.open &&
      S &&
      S.Rev === dlgRev &&
      s.Rev === S.Rev + 1 &&
      S.Resolve &&
      !s.Resolve &&
      s.Message.includes('DaVinci Resolve')
    )
      dlgRev = s.Rev;
    S = s;
    off = false;
    if (redraw) {
      render();
      if (modal.open && dlgRev !== S.Rev)
        $('#problem').textContent =
          'El proyecto ha cambiado. Cierra y vuelve a abrir esta ventana antes de guardar.';
    } else {
      if (headerChanged) toolbar();
      warnings();
      document.querySelectorAll('[data-t]').forEach((node) => {
        let p = projects().find((x) => x.ID === node.dataset.id),
          n = +node.dataset.t;
        if (p) {
          let v = clock(n < 0 ? total(p) : p.Steps[n].Ms);
          if (node.textContent !== v) node.textContent = v;
        }
      });
    }
  } catch (e) {
    if (at === serial) {
      off = true;
      alertBox.textContent = e.message;
      alertBox.className = 'error';
    }
  } finally {
    reading = false;
  }
}
function toolbar() {
  bar.innerHTML =
    '<div class="top"><div class="brand"><img src="/icon.svg" width="32" height="32" alt="">Corte</div><nav>' +
    button('home', 'Proyectos', 'PanelsTopLeft', 'bare navsel') +
    button('rates', 'Tarifas', 'BadgeEuro', 'bare') +
    '</nav><div class="flex"></div><button class="bare resolve ' +
    (S.Resolve ? 'on' : '') +
    '" data-act="settings" title="Conexión con DaVinci Resolve"><i></i>Resolve ' +
    (S.Resolve ? 'conectado' : 'cerrado') +
    '</button>' +
    tiny('settings', 'Settings', 'Ajustes y copias') +
    '<span class="vsep"></span>' +
    button('new', 'Nuevo proyecto', 'Plus', 'primary') +
    '</div>';
}
function warnings() {
  alertBox.textContent = S.Warning || S.Message;
  alertBox.className = S.Warning ? 'error' : '';
}
function render() {
  toolbar();
  warnings();
  if (!current()) selected = (focusProject() || projects()[0])?.ID || '';
  document.title = 'Corte · ' + (current()?.Name || 'Proyectos');
  if (!projects().length) {
    empty();
    return;
  }
  const top = $('#items')?.scrollTop || 0;
  root.innerHTML =
    '<aside><div class="row mine"><h2>Mis proyectos</h2><span class="count">' +
    projects().length +
    '</span></div><div class="row search"><label>' +
    I('Search', 17) +
    '<input type="search" id="q" placeholder="Buscar proyecto" aria-label="Buscar proyecto" value="' +
    esc(query) +
    '"></label>' +
    button(
      'filter',
      '',
      'SlidersHorizontal',
      'square ' + (kind || filter ? 'selected' : ''),
      '',
      'Filtrar proyectos',
    ) +
    '</div><div id="chips"></div><div id="items"></div></aside><article id="detail"></article>';
  $('#q').oninput = (e) => {
    query = e.target.value;
    list();
  };
  list();
  $('#items').scrollTop = top;
  project();
}
function empty() {
  root.innerHTML =
    '<div class="welcome"><div class="eyebrow"><span class="dash"></span> NUEVO PROYECTO</div><h1>¿Qué vas a editar?</h1><p>Elige un tipo de vídeo para empezar con su lista de fases.</p><div class="choices">' +
    S.Types.map(
      (x, k) =>
        '<button data-act="new" data-val="' +
        k +
        '" class="choice" style="--type:' +
        colors[k] +
        '"><div class="cover">' +
        pic(k) +
        '</div><div class="caption"><div class="row">' +
        I(typeIcons[k], 22) +
        '<h2>' +
        x +
        '</h2><span class="flex"></span>' +
        I('ArrowUpRight', 19) +
        '</div><small>' +
        [
          'Cortes al ritmo de la música, efectos y color.',
          'Partidas, momentos destacados y subtítulos.',
          'Ediciones rápidas para TikTok, Reels o Shorts.',
        ][k] +
        '</small></div></button>',
    ).join('') +
    '</div><footer>' +
    I('HardDrive', 16) +
    ' Guardado local en este equipo<span>·</span>' +
    button('import', 'Restaurar una copia', '', 'text') +
    '</footer></div>';
}
function list() {
  const norm = (x) =>
    x
      .toLowerCase()
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '');
  const visible = projects()
    .filter(
      (p) =>
        (!kind || p.Kind === +kind) &&
        (!filter || p.Status === filter) &&
        norm(p.Name).includes(norm(query.trim())),
    )
    .sort((a, b) => Number(running(b)) - Number(running(a)) || b.Updated - a.Updated);
  $('#chips').innerHTML =
    kind || filter
      ? button('clear', [kind ? shortType(+kind) : '', filter].filter(Boolean).join(' · '), 'X', 'text')
      : '';
  $('#items').innerHTML =
    visible
      .map(
        (p) =>
          '<button class="item ' +
          (selected === p.ID ? 'active' : '') +
          '" data-act="select" data-val="' +
          p.ID +
          '"><span class="tile" style="--type:' +
          colors[p.Kind] +
          '">' +
          I(typeIcons[p.Kind], 20) +
          '</span><span class="meta"><strong>' +
          esc(p.Name) +
          '</strong><span class="between">' +
          status(p) +
          timer(p) +
          '</span></span></button>',
      )
      .join('') || '<p class="zero">Sin coincidencias.</p>';
}
function project() {
  const p = current(),
    n = idx(p),
    count = p.Steps.length,
    done = closed(p),
    live = running(p),
    arch = dead(p),
    k = p.Kind;
  const f = p.Steps[n],
    q = S.Quotes[p.ID],
    other = focusProject();
  let main = live
    ? button('pause', 'Pausar', 'Pause', 'primary')
    : done
      ? button('reopen', 'Reabrir', 'RotateCcw')
      : arch
        ? button('recover', 'Recuperar', 'ArchiveRestore', 'primary')
        : button('start', p.Status === 'Planificado' ? 'Iniciar' : 'Reanudar', 'Play', 'primary');
  if (done)
    main =
      button(
        'publish',
        p.Status === 'Publicado' ? 'Quitar publicación' : 'Marcar publicado',
        'Check',
        'primary',
      ) + main;
  const progress = Math.round((n * 100) / count);
  $('#detail').innerHTML =
    (other && other.ID !== p.ID
      ? '<div class="other">' +
        I('Timer', 16) +
        '<span>En producción · <b>' +
        esc(other.Name) +
        '</b></span><div class="flex"></div>' +
        button('select', 'Ver proyecto', 'ArrowRight', 'text', other.ID) +
        '</div>'
      : '') +
    '<section class="hero" style="--type:' +
    colors[k] +
    '"><div class="visual">' +
    pic(k) +
    '</div><div class="row">' +
    type(k) +
    '<span class="sep">/</span>' +
    status(p) +
    '<span class="flex"></span>' +
    tiny('options', 'Ellipsis', 'Opciones del proyecto') +
    '</div><h1>' +
    esc(p.Name) +
    '</h1><div class="row herofoot"><div><div class="label">TIEMPO TOTAL</div><div class="big">' +
    timer(p) +
    '</div></div><div class="current"><div class="label">' +
    (done ? 'DURACIÓN FINAL' : arch ? 'ÚLTIMA FASE' : 'FASE ACTUAL') +
    '</div><div class="phasename">' +
    (done ? clock(p.Seconds * 1000) : S.Phases[f.Key]) +
    '</div></div><span class="flex"></span>' +
    main +
    '</div></section>' +
    '<div class="columns ' +
    (done ? 'end' : '') +
    '"><section class="box workflow"><div class="row"><h2>Fases de edición</h2><span class="flex"></span><span class="fraction">' +
    n +
    ' de ' +
    count +
    '</span>' +
    (!done && !arch ? tiny('steps', 'Settings2', 'Personalizar fases') : '') +
    '</div>' +
    '<div class="progress" aria-label="' +
    progress +
    ' %">' +
    p.Steps.map((s) => '<span class="' + s.Result + '"></span>').join('') +
    '</div>' +
    '<div class="steps">' +
    p.Steps.map((s, i) => {
      let now = n === i && !arch,
        showBack = n - 1 === i && !arch && !done,
        final = i === count - 1;
      let icon =
        s.Result === 'done'
          ? 'Check'
          : s.Result === 'skip'
            ? 'SkipForward'
            : now
              ? final
                ? 'CheckCheck'
                : 'Check'
              : 'LockKeyhole';
      let check = now
        ? button(
            final ? 'finish' : 'done',
            '',
            icon,
            'check currentcheck',
            i,
            final ? 'Finalizar vídeo' : 'Completar ' + S.Phases[s.Key],
          )
        : '<span class="check">' + I(icon, 15) + '</span>';
      return (
        '<div class="step ' +
        (now ? 'now' : s.Result || 'later') +
        '">' +
        check +
        '<span class="stepname">' +
        S.Phases[s.Key] +
        '</span>' +
        (s.Result === 'skip' ? '<small>Omitida</small>' : '') +
        '<span class="flex"></span>' +
        (now && final ? button('finish', 'Finalizar', '', 'text') : '') +
        (live && now ? '<span class="eq"><b></b><b></b><b></b></span>' : '') +
        (i <= n && !done && !arch && !live
          ? button('time', timer(p, i), '', 'timelink', i, 'Corregir tiempo de ' + S.Phases[s.Key])
          : timer(p, i)) +
        (now && !final
          ? tiny('skip', 'SkipForward', 'Omitir fase', i)
          : showBack
            ? tiny('back', 'Undo2', 'Volver a ' + S.Phases[s.Key])
            : '<span class="emptyicon"></span>') +
        '</div>'
      );
    }).join('') +
    '</div>' +
    (!done && !arch
      ? '<div class="hint">' +
        I('Info', 15) +
        (live
          ? 'Al marcar una fase, el contador pasa a la siguiente.'
          : 'Marca la fase actual para avanzar. Pulsa un tiempo para ajustarlo.') +
        '</div>'
      : '') +
    '</section>' +
    '<div class="sidecards">' +
    (done ? budget(p, q) : '') +
    '<section class="box notes"><div class="row">' +
    I('NotebookPen', 18) +
    '<h3>Notas</h3><span class="flex"></span>' +
    tiny('note', 'Pencil', 'Editar notas') +
    '</div><button type="button" class="notetext ' +
    (p.Note ? '' : 'blank') +
    '" data-act="note">' +
    (p.Note ? esc(p.Note) : '¿Por dónde ibas? Anota aquí lo que quieras recordar.') +
    '</button></section>' +
    (!done
      ? '<section class="box locked"><div class="row">' +
        I('BadgeEuro', 19) +
        '<h3>Presupuesto</h3><span class="flex"></span>' +
        I('LockKeyhole', 16) +
        '</div><p>Finaliza el vídeo para comparar el cobro por hora y por minuto de vídeo.</p>' +
        button('rates', 'Configurar tarifas', 'ArrowUpRight', 'text') +
        '</section>'
      : '') +
    '</div></div>';
}
function budget(p, q) {
  const h = total(p);
  const advice =
    h && q.Hour
      ? '<p class="advice">Para cubrir el importe por horas, cobra al menos <b>' +
        money(Math.ceil((q.Hour * 60) / p.Seconds)) +
        '/min</b> de vídeo final.</p>'
      : '<p class="advice">Revisa el tiempo y las tarifas por hora. Puedes reabrir el proyecto para corregirlos.</p>';
  return (
    '<section class="box budget"><div class="row">' +
    I('BadgeEuro', 20) +
    '<h3>Presupuesto</h3></div><div class="estimate"><small>Por hora trabajada</small><strong>' +
    money(q.Hour) +
    '</strong><small>' +
    (h ? money(Math.round((q.Hour * 3600000) / h)) + '/h de media' : 'Sin tiempo registrado') +
    '</small></div><div class="estimate"><small>Por minuto de vídeo</small><strong>' +
    money(q.Minute) +
    '</strong><small>' +
    money(p.Steps.reduce((sum, s) => sum + (s.Result === 'done' ? p.Prices[s.Key].Minute : 0), 0)) +
    '/min final</small></div>' +
    advice +
    button('quote', 'Ver desglose', 'ListChecks', 'full') +
    '</section>'
  );
}
function popup(title, body, label = '', submit = null, cls = '', color = 'primary') {
  dlgRev = S.Rev;
  dlgID = selected;
  modal.className = cls;
  modal.innerHTML =
    '<form id="form"><header class="row"><h2>' +
    esc(title) +
    '</h2><span class="flex"></span>' +
    tiny('close', 'X', 'Cerrar') +
    '</header><div class="content">' +
    body +
    '<p id="problem" role="alert"></p></div>' +
    (label
      ? '<footer>' +
        button('close', 'Cancelar', '', 'bare') +
        '<button type="submit" class="' +
        color +
        '">' +
        label +
        '</button></footer>'
      : '') +
    '</form>';
  $('#form').onsubmit = (e) => {
    e.preventDefault();
    if (!busy && submit) submit();
  };
  if (!modal.open) modal.showModal();
  modal.scrollTop = 0;
  modal.querySelector('[autofocus]')?.focus();
}
function confirmOp(title, body, label, fn, danger = false) {
  popup(title, '<p>' + body + '</p>', label, fn, '', danger ? 'danger' : 'primary');
}
function nameField(p) {
  return (
    '<label class="field">Nombre del vídeo<input autofocus required id="name" maxlength="110" autocomplete="off" placeholder="Ej. Desventuras en Dark Souls" value="' +
    esc(p?.Name || '') +
    '"></label>'
  );
}
function stepChoices(k, p) {
  let set = p ? p.Steps.map((s) => s.Key) : S.Templates[k];
  let fence = p ? (p.Steps[idx(p) - 1]?.Key ?? -1) : -1;
  return (
    '<div class="checks">' +
    S.Phases.map((name, i) => {
      let fixed = [0, 2, 9].includes(i) || i <= fence || p?.Steps.some((s) => s.Key === i && s.Ms > 0);
      return (
        '<label class="' +
        (fixed ? 'fixed' : '') +
        '"><input type="checkbox" class="phase" value="' +
        i +
        '" ' +
        (set.includes(i) ? 'checked ' : '') +
        (fixed ? 'disabled' : '') +
        '>' +
        name +
        '</label>'
      );
    }).join('') +
    '</div><small>Las fases se hacen en orden. Puedes omitir las que no necesites durante el montaje.</small>'
  );
}
function values() {
  return [...document.querySelectorAll('.phase:checked')].map((el) => +el.value);
}
function create(k) {
  popup(
    'Nuevo proyecto',
    nameField() +
      '<div class="field">Tipo de vídeo<div class="typechoice">' +
      S.Types.map(
        (x, i) =>
          '<label style="--type:' +
          colors[i] +
          '"><input type="radio" name="kind" value="' +
          i +
          '" ' +
          (i === k ? 'checked' : '') +
          '>' +
          I(typeIcons[i], 23) +
          x +
          '</label>',
      ).join('') +
      '</div></div><details><summary>' +
      I('ListChecks', 17) +
      ' Personalizar fases <span class="flex"></span>' +
      I('ChevronDown', 16) +
      '</summary><div id="stepchoices">' +
      stepChoices(k) +
      '</div></details>',
    'Crear proyecto',
    () =>
      change(
        'create',
        { Name: $('#name').value, Kind: +$('input[name=kind]:checked').value, Steps: values() },
        'Proyecto creado',
      ),
    'wide',
  );
  document.querySelectorAll('input[name=kind]').forEach(
    (x) =>
      (x.onchange = () => {
        $('#stepchoices').innerHTML = stepChoices(+x.value);
      }),
  );
}
function rateTable() {
  return (
    '<table class="rates"><thead><tr><th>Fase</th><th>€/h de trabajo</th><th>€/min final</th></tr></thead><tbody>' +
    S.Phases.map(
      (s, i) =>
        '<tr><td>' +
        s +
        '</td>' +
        ['Hour', 'Minute']
          .map(
            (v, j) =>
              '<td><input required aria-label="' +
              s +
              ' ' +
              (j ? 'por minuto' : 'por hora') +
              '" inputmode="decimal" type="number" step="0.01" min="0" max="10000" value="' +
              (S.Book.Rates[i][v] / 100).toFixed(2) +
              '" id="r' +
              i +
              v +
              '"></td>',
          )
          .join('') +
        '</tr>',
    ).join('') +
    '</tbody></table>'
  );
}
function rates() {
  popup(
    'Tarifas por fase',
    '<p>Son valores de ejemplo. Ajusta cada tarifa a lo que quieras cobrar. Usa 0 para incluir una fase sin coste.</p>' +
      rateTable() +
      '<small>Por hora se suma el tiempo de cada fase × su tarifa. Por minuto se multiplica la duración final por la suma de las tarifas de las fases realizadas. Las fases omitidas no se cobran. Los cambios se aplican al finalizar, sin modificar presupuestos cerrados.</small>',
    'Guardar tarifas',
    () => {
      let Rates = S.Phases.map((_, i) => ({
        Hour: Math.round(+$('#r' + i + 'Hour').value * 100),
        Minute: Math.round(+$('#r' + i + 'Minute').value * 100),
      }));
      change('rates', { Rates }, 'Tarifas guardadas');
    },
    'wide',
  );
}
function quoteDetails(p) {
  const q = S.Quotes[p.ID];
  popup(
    'Desglose del presupuesto',
    '<p><b>' +
      esc(p.Name) +
      '</b><br>' +
      clock(total(p)) +
      ' de trabajo · ' +
      clock(p.Seconds * 1000) +
      ' de vídeo final</p><table class="bill"><thead><tr><th>Fase</th><th>Tiempo</th><th>Por hora</th><th>Por minuto</th></tr></thead><tbody>' +
      p.Steps.map(
        (s, i) =>
          '<tr><td>' +
          S.Phases[s.Key] +
          (s.Result === 'skip' ? '<small>Omitida</small>' : '') +
          '</td><td class="mono">' +
          clock(s.Ms) +
          '</td>' +
          ['Hour', 'Minute']
            .map(
              (mode, j) =>
                '<td>' +
                money(q.Lines[i][mode]) +
                (s.Result === 'done'
                  ? '<small>' + money(p.Prices[s.Key][mode]) + (j ? '/min' : '/h') + '</small>'
                  : '') +
                '</td>',
            )
            .join('') +
          '</tr>',
      ).join('') +
      '</tbody><tfoot><tr><th>Total</th><th></th><th>' +
      money(q.Hour) +
      '</th><th>' +
      money(q.Minute) +
      '</th></tr></tfoot></table><small>Son dos formas alternativas de cobrar. Cada importe se redondea por fase. Impuestos y gastos externos aparte.</small><div class="row actions">' +
      button('copy', 'Copiar resumen', 'Copy') +
      '</div>',
    '',
    '',
    'widest',
  );
}
function hours(t, includeHours = true) {
  let parts = clock(t * 1000).split(':');
  return (
    '<div class="duration">' +
    (includeHours ? ['Horas', 'Minutos', 'Segundos'] : ['Minutos', 'Segundos'])
      .map((v, i) => {
        let j = includeHours ? i : i + 1;
        return (
          '<label>' +
          v +
          '<input type="number" required id="d' +
          j +
          '" min="0" max="' +
          (j === 0 ? '9999' : j === 1 && !includeHours ? '59999' : '59') +
          '" value="' +
          (j === 1 && !includeHours ? pad(t / 60) : parts[j]) +
          '" ' +
          (i ? '' : 'autofocus') +
          '></label>'
        );
      })
      .join('') +
    '</div>'
  );
}
function duration() {
  return Number($('#d0')?.value || 0) * 3600 + Number($('#d1').value) * 60 + Number($('#d2').value);
}
function settings() {
  popup(
    'Ajustes',
    '<div class="row toggle"><div><b>Iniciar Corte con Windows</b><p>Al iniciar sesión, Corte se quedará en la bandeja. Mientras esté en ejecución, abrirá la ventana al detectar Resolve.</p></div><label class="switch"><input id="auto" aria-label="Abrir con DaVinci Resolve" type="checkbox" ' +
      (S.Startup ? 'checked' : '') +
      '><span></span></label></div><p>Al cerrar Resolve se pausa el proyecto activo. Cerrar solo la ventana de Corte mantiene el contador en marcha. Para detener la aplicación, haz clic derecho en su icono de la bandeja y elige «Pausar y salir».</p><hr><h3>Datos locales</h3><p>La copia incluye proyectos, tiempos, notas y tarifas. Los archivos de vídeo originales se quedan en sus carpetas.</p><div class="options">' +
      button('folder', 'Abrir carpeta de datos', 'FolderOpen') +
      button('export', 'Exportar copia de seguridad', 'Download') +
      button('import', 'Restaurar una copia', 'Upload') +
      '</div>',
    'Guardar ajustes',
    () => change('startup', { Amount: $('#auto').checked ? 1 : 0 }, 'Ajustes guardados'),
    'wide',
  );
}
function restore() {
  const el = document.createElement('input');
  el.type = 'file';
  el.accept = '.json,application/json';
  el.onchange = async () => {
    const file = el.files[0];
    if (!file) return;
    try {
      if (file.size > 32 * 1024 * 1024) throw Error();
      const data = JSON.parse(await file.text());
      if (data.Version !== 1 || !Array.isArray(data.Projects) || !Array.isArray(data.Rates)) throw Error();
      confirmOp(
        'Restaurar copia',
        'Se reemplazarán los datos actuales por los ' +
          data.Projects.length +
          ' proyectos de <b>' +
          esc(file.name) +
          '</b>. Antes se guardará una copia de los datos actuales. Los cronómetros quedarán en pausa.',
        'Restaurar',
        () => change('restore', { Data: data }, 'Copia restaurada'),
        true,
      );
    } catch {
      trouble('Elige una copia JSON de Corte de hasta 32 MB.');
    }
  };
  el.click();
}
function options(p) {
  popup(
    'Opciones del proyecto',
    '<div class="options">' +
      button('rename', 'Cambiar nombre', 'Pencil') +
      (!closed(p) && !dead(p)
        ? button('steps', 'Personalizar fases', 'Settings2') +
          button('drop', 'Marcar como abandonado', 'Archive')
        : '') +
      (closed(p) ? button('reopen', 'Reabrir para corregir', 'RotateCcw') : '') +
      (dead(p) ? button('recover', 'Recuperar proyecto', 'ArchiveRestore') : '') +
      button('delete', 'Eliminar proyecto', 'Trash2', 'del') +
      '</div>',
  );
}
function selectField(id, label, items, value) {
  return (
    '<label class="field">' +
    label +
    '<select id="' +
    id +
    '"><option value="">Todos</option>' +
    items
      .map(([v, t]) => '<option value="' + v + '" ' + (v === value ? 'selected' : '') + '>' + t + '</option>')
      .join('') +
    '</select></label>'
  );
}
function action(a, v) {
  const p = current();
  switch (a) {
    case 'close':
      modal.close();
      break;
    case 'home':
      query = kind = filter = '';
      if (focusProject()) selected = focusProject().ID;
      render();
      break;
    case 'new':
      create(+v || 0);
      break;
    case 'settings':
      settings();
      break;
    case 'rates':
      rates();
      break;
    case 'options':
      options(p);
      break;
    case 'export':
      change(a);
      break;
    case 'folder':
      request({ Op: 'folder' }).catch((e) => trouble(e.message));
      break;
    case 'import':
      restore();
      break;
    case 'select':
      selected = v;
      list();
      project();
      document.title = 'Corte · ' + current().Name;
      if (innerWidth < 830) $('#detail').scrollIntoView({ behavior: 'smooth' });
      break;
    case 'filter':
      popup(
        'Filtrar proyectos',
        selectField(
          'kind',
          'Tipo de vídeo',
          S.Types.map((t, i) => [String(i), t]),
          kind,
        ) +
          selectField(
            'filter',
            'Estado',
            S.Statuses.map((t) => [t, t]),
            filter,
          ),
        'Aplicar',
        () => {
          kind = $('#kind').value;
          filter = $('#filter').value;
          modal.close();
          render();
        },
      );
      break;
    case 'clear':
      kind = filter = '';
      render();
      break;
    case 'rename':
      popup('Cambiar nombre', nameField(p), 'Guardar', () =>
        change(a, { Name: $('#name').value }, 'Nombre actualizado'),
      );
      break;
    case 'note':
      popup(
        'Notas del proyecto',
        '<textarea id="note" autofocus maxlength="9500" rows="8" placeholder="¿Por dónde ibas?">' +
          esc(p.Note) +
          '</textarea>',
        'Guardar nota',
        () => change(a, { Note: $('#note').value }, 'Nota guardada'),
      );
      break;
    case 'steps':
      popup('Personalizar fases', stepChoices(p.Kind, p), 'Guardar fases', () =>
        change(a, { Steps: values() }, 'Fases actualizadas'),
      );
      break;
    case 'start':
      if (focusProject())
        confirmOp(
          'Cambiar de proyecto',
          'Se pausará <b>' +
            esc(focusProject().Name) +
            '</b> y empezará el contador de <b>' +
            esc(p.Name) +
            '</b>.',
          'Cambiar e iniciar',
          () => change(a),
        );
      else change(a, {}, !S.Resolve ? 'Contando tiempo sin Resolve. Acuérdate de pausar al terminar.' : '');
      break;
    case 'pause':
    case 'recover':
    case 'publish':
    case 'back':
      change(a);
      break;
    case 'done':
      change(a, { Index: +v });
      break;
    case 'skip': {
      const go = () => change(a, { Index: +v }, 'Fase omitida. No se cobrará.');
      if (p.Steps[+v].Ms > 1000)
        confirmOp(
          'Omitir fase',
          'Se conservará el tiempo de esta fase en el total, pero no se incluirá en el precio.',
          'Omitir',
          go,
        );
      else go();
      break;
    }
    case 'drop':
      confirmOp(
        'Abandonar proyecto',
        'El contador se detendrá y el proyecto conservará sus fases y sus tiempos. Podrás recuperarlo en cualquier momento.',
        'Abandonar',
        () => change(a),
      );
      break;
    case 'delete':
      confirmOp(
        'Eliminar proyecto',
        'Se eliminará <b>' +
          esc(p.Name) +
          '</b> de la lista, con sus tiempos y notas. Los archivos de vídeo no se tocarán.',
        'Eliminar',
        () => change(a, {}, 'Proyecto eliminado'),
        true,
      );
      break;
    case 'time':
      popup(
        'Corregir tiempo',
        '<p>' +
          S.Phases[p.Steps[+v].Key] +
          ' · Se actualizará el total del proyecto.</p>' +
          hours(p.Steps[+v].Ms / 1000),
        'Guardar tiempo',
        () => change(a, { Index: +v, Amount: duration() * 1000 }, 'Tiempo actualizado'),
      );
      break;
    case 'finish':
      popup(
        'Finalizar vídeo',
        '<p>Introduce la duración del archivo renderizado. Al finalizar se detendrá el contador y se calcularán los dos importes con tus tarifas actuales.</p>' +
          hours(0, false) +
          '<small>Para un vídeo de un minuto y medio, escribe 1 en minutos y 30 en segundos.</small>',
        'Finalizar y calcular',
        () => change(a, { Amount: duration() }, 'Presupuesto calculado'),
      );
      break;
    case 'reopen':
      confirmOp(
        'Reabrir proyecto',
        'Volverás a Renderizado en pausa y se retirará el presupuesto. Al finalizar de nuevo se aplicarán las tarifas vigentes.',
        'Reabrir',
        () => change(a),
      );
      break;
    case 'quote':
      quoteDetails(p);
      break;
    case 'copy': {
      const q = S.Quotes[p.ID];
      navigator.clipboard
        .writeText(
          [
            p.Name,
            'Tiempo de trabajo · ' + clock(total(p)),
            'Duración final · ' + clock(p.Seconds * 1000),
            'Por hora trabajada · ' + money(q.Hour),
            'Por minuto de vídeo · ' + money(q.Minute),
            'Importes alternativos. Impuestos aparte.',
          ].join('\n'),
        )
        .then(() => {
          modal.close();
          toast('Resumen copiado');
        })
        .catch(() => trouble('El navegador no permitió copiar. Selecciona el texto del desglose.'));
      break;
    }
  }
}

document.addEventListener('click', (e) => {
  const b = e.target.closest('button[data-act]');
  if (b && !busy) action(b.dataset.act, b.dataset.val || '');
});
modal.addEventListener('click', (e) => {
  if (e.target === modal) {
    let r = modal.getBoundingClientRect();
    if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom) modal.close();
  }
});
document.addEventListener('visibilitychange', () => {
  if (!document.hidden) refresh();
});
refresh();
setInterval(refresh, 1000);
