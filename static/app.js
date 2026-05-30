const API = '/api';

function $(sel) { return document.querySelector(sel); }
function $$(sel) { return document.querySelectorAll(sel); }

let currentPage = 'dashboard';

window.addEventListener('hashchange', route);
window.addEventListener('load', route);

function route() {
  const hash = location.hash || '#/';
  const map = {
    '#/': 'dashboard',
    '#/students': 'students',
    '#/sessions': 'sessions',
    '#/ammo': 'ammo',
    '#/trend': 'trend',
  };
  currentPage = map[hash] || 'dashboard';
  $$('.nav-link').forEach(l => l.classList.remove('active'));
  const activeLink = $(`.nav-link[data-page="${currentPage}"]`);
  if (activeLink) activeLink.classList.add('active');
  renderPage();
}

async function api(path, opts = {}) {
  const res = await fetch(API + path, {
    headers: { 'Content-Type': 'application/json' },
    ...opts,
  });
  if (opts.body && typeof opts.body === 'object') {
    opts.body = JSON.stringify(opts.body);
  }
  return res;
}

async function apiGet(path) {
  const res = await fetch(API + path);
  return res.json();
}

async function apiPost(path, body) {
  const res = await fetch(API + path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  return res.json();
}

async function apiPut(path, body) {
  const res = await fetch(API + path, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  return res.json();
}

async function apiDelete(path) {
  const res = await fetch(API + path, { method: 'DELETE' });
  return res.json();
}

function renderPage() {
  const content = $('#content');
  switch (currentPage) {
    case 'dashboard': renderDashboard(content); break;
    case 'students': renderStudents(content); break;
    case 'sessions': renderSessions(content); break;
    case 'ammo': renderAmmo(content); break;
    case 'trend': renderTrend(content); break;
  }
}

async function renderDashboard(el) {
  const data = await apiGet('/dashboard');
  let warningHTML = '';
  if (data.warnings && data.warnings.length > 0) {
    const items = data.warnings.map(w =>
      `<strong>${w.caliber}</strong>: 仅剩 ${w.stock} 发`
    ).join('、');
    warningHTML = `
      <div class="warning-banner">
        <span class="warning-icon">&#9888;</span>
        <span>弹药库存警告 — ${items}</span>
      </div>`;
  }

  el.innerHTML = `
    <h1 class="page-title">管理面板</h1>
    ${warningHTML}
    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-value">${data.total_students}</div>
        <div class="stat-label">学员总数</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">${data.monthly_sessions}</div>
        <div class="stat-label">本月训练场次</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">${data.total_ammo_stock}</div>
        <div class="stat-label">弹药总库存（发）</div>
      </div>
    </div>
    <div class="stats-grid" style="grid-template-columns: repeat(2, 1fr);">
      <div class="stat-card" style="cursor:pointer;border-top-color:var(--success)" onclick="location.hash='#/students'">
        <div style="font-size:40px;margin-bottom:8px">&#9823;</div>
        <div class="stat-label">学员档案管理</div>
      </div>
      <div class="stat-card" style="cursor:pointer;border-top-color:var(--danger)" onclick="location.hash='#/sessions'">
        <div style="font-size:40px;margin-bottom:8px">&#8982;</div>
        <div class="stat-label">训练记录管理</div>
      </div>
    </div>`;
}

async function renderStudents(el) {
  const students = await apiGet('/students');
  let rows = '';
  if (students.length === 0) {
    rows = `<tr><td colspan="5" class="empty-state"><div class="empty-state-icon">&#9823;</div><div class="empty-state-text">暂无学员数据</div></td></tr>`;
  } else {
    students.forEach(s => {
      const tagClass = s.license_type === 'competitive' ? 'license-competitive' :
                        s.license_type === 'hunting' ? 'license-hunting' : 'license-none';
      const tagText = s.license_type === 'competitive' ? '竞技' :
                       s.license_type === 'hunting' ? '猎用' : '无证体验';
      rows += `<tr>
        <td>${s.id}</td>
        <td><strong>${s.nickname}</strong></td>
        <td>${s.id_last_four}</td>
        <td><span class="license-tag ${tagClass}">${tagText}</span></td>
        <td class="actions-cell">
          <button class="btn btn-ghost btn-sm" onclick="editStudent(${s.id},'${esc(s.nickname)}','${s.id_last_four}','${s.license_type}')">编辑</button>
          <button class="btn btn-danger btn-sm" onclick="deleteStudent(${s.id})">删除</button>
        </td>
      </tr>`;
    });
  }

  el.innerHTML = `
    <h1 class="page-title">学员档案</h1>
    <div class="toolbar">
      <div></div>
      <button class="btn btn-primary" onclick="showAddStudent()">&#43; 新增学员</button>
    </div>
    <table>
      <thead><tr><th>ID</th><th>昵称</th><th>证件号后四位</th><th>许可类型</th><th>操作</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>`;
}

function esc(str) {
  return String(str).replace(/'/g, "\\'").replace(/"/g, '&quot;');
}

function showAddStudent() {
  openModal('新增学员', studentFormHTML());
}

function editStudent(id, nickname, idLastFour, licenseType) {
  openModal('编辑学员', studentFormHTML(nickname, idLastFour, licenseType, id));
}

function studentFormHTML(nickname, idLastFour, licenseType, editId) {
  nickname = nickname || '';
  idLastFour = idLastFour || '';
  licenseType = licenseType || 'none';
  const action = editId ? `saveStudent(${editId})` : 'addStudent()';
  return `
    <form onsubmit="event.preventDefault();${action}">
      <div class="form-group">
        <label>昵称</label>
        <input type="text" id="f-nickname" value="${nickname}" required maxlength="20">
      </div>
      <div class="form-group">
        <label>证件号后四位</label>
        <input type="text" id="f-idlastfour" value="${idLastFour}" required maxlength="4" pattern="\\d{4}" title="请输入4位数字">
      </div>
      <div class="form-group">
        <label>枪械许可类型</label>
        <select id="f-license">
          <option value="competitive" ${licenseType==='competitive'?'selected':''}>竞技</option>
          <option value="hunting" ${licenseType==='hunting'?'selected':''}>猎用</option>
          <option value="none" ${licenseType==='none'?'selected':''}>无证体验</option>
        </select>
      </div>
      <div class="form-actions">
        <button type="button" class="btn btn-ghost" onclick="closeModal()">取消</button>
        <button type="submit" class="btn btn-primary">保存</button>
      </div>
    </form>`;
}

async function addStudent() {
  const body = {
    nickname: $('#f-nickname').value.trim(),
    id_last_four: $('#f-idlastfour').value.trim(),
    license_type: $('#f-license').value,
  };
  await apiPost('/students', body);
  closeModal();
  renderStudents($('#content'));
}

async function saveStudent(id) {
  const body = {
    nickname: $('#f-nickname').value.trim(),
    id_last_four: $('#f-idlastfour').value.trim(),
    license_type: $('#f-license').value,
  };
  await apiPut(`/students/${id}`, body);
  closeModal();
  renderStudents($('#content'));
}

async function deleteStudent(id) {
  if (!confirm('确认删除该学员？关联的训练记录也将被删除。')) return;
  await apiDelete(`/students/${id}`);
  renderStudents($('#content'));
}

async function renderSessions(el) {
  const [sessions, students, ammoList] = await Promise.all([
    apiGet('/sessions'),
    apiGet('/students'),
    apiGet('/ammo'),
  ]);

  let rows = '';
  if (sessions.length === 0) {
    rows = `<tr><td colspan="9" class="empty-state"><div class="empty-state-icon">&#8982;</div><div class="empty-state-text">暂无训练记录</div></td></tr>`;
  } else {
    sessions.forEach(s => {
      rows += `<tr>
        <td>${s.id}</td>
        <td><strong>${s.student_nickname}</strong></td>
        <td>${s.date}</td>
        <td>${s.firearm_model}</td>
        <td>${s.target_number}</td>
        <td>${s.rounds}</td>
        <td>${s.ammo_used}</td>
        <td><strong>${s.avg_score.toFixed(1)}</strong></td>
        <td class="actions-cell">
          <button class="btn btn-ghost btn-sm" onclick="location.hash='#/trend';setTimeout(()=>showTrendForStudent(${s.student_id}),300)">趋势</button>
          <button class="btn btn-danger btn-sm" onclick="deleteSession(${s.id})">删除</button>
        </td>
      </tr>`;
    });
  }

  window._studentsCache = students;
  window._ammoCache = ammoList;

  el.innerHTML = `
    <h1 class="page-title">训练记录</h1>
    <div class="toolbar">
      <div></div>
      <button class="btn btn-primary" onclick="showAddSession()">&#43; 新增训练记录</button>
    </div>
    <table>
      <thead><tr><th>ID</th><th>学员</th><th>日期</th><th>枪械型号</th><th>靶位号</th><th>轮数</th><th>消耗弹数</th><th>平均环数</th><th>操作</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>`;
}

function showAddSession() {
  const students = window._studentsCache || [];
  const ammoList = window._ammoCache || [];
  const today = new Date().toISOString().split('T')[0];
  const studentOpts = students.map(s => `<option value="${s.id}">${s.nickname} (${s.id_last_four})</option>`).join('');
  const caliberOpts = ammoList.map(a => `<option value="${a.caliber}">${a.caliber} (库存: ${a.stock})</option>`).join('');

  openModal('新增训练记录', `
    <form onsubmit="event.preventDefault();addSession()">
      <div class="form-group">
        <label>学员</label>
        <select id="f-session-student" required>${studentOpts}</select>
      </div>
      <div class="form-group">
        <label>日期</label>
        <input type="date" id="f-session-date" value="${today}" required>
      </div>
      <div class="form-group">
        <label>枪械型号</label>
        <input type="text" id="f-session-model" required placeholder="如：Glock 17" maxlength="30">
      </div>
      <div class="form-group">
        <label>弹药口径</label>
        <select id="f-session-caliber" required>${caliberOpts}</select>
      </div>
      <div class="form-group">
        <label>靶位号</label>
        <input type="number" id="f-session-target" required min="1" max="99" value="1">
      </div>
      <div class="form-group">
        <label>射击轮数</label>
        <input type="number" id="f-session-rounds" required min="1" value="1">
      </div>
      <div class="form-group">
        <label>消耗弹数</label>
        <input type="number" id="f-session-ammo" required min="1" value="10">
      </div>
      <div class="form-group">
        <label>平均环数 (0-10)</label>
        <input type="number" id="f-session-score" required min="0" max="10" step="0.1" value="7.0">
      </div>
      <div class="form-actions">
        <button type="button" class="btn btn-ghost" onclick="closeModal()">取消</button>
        <button type="submit" class="btn btn-primary">提交并扣减弹药</button>
      </div>
    </form>`);
}

async function addSession() {
  const body = {
    student_id: parseInt($('#f-session-student').value),
    date: $('#f-session-date').value,
    firearm_model: $('#f-session-model').value.trim(),
    caliber: $('#f-session-caliber').value,
    target_number: parseInt($('#f-session-target').value),
    rounds: parseInt($('#f-session-rounds').value),
    ammo_used: parseInt($('#f-session-ammo').value),
    avg_score: parseFloat($('#f-session-score').value),
  };
  const res = await apiPost('/sessions', body);
  if (res.error) {
    alert(res.error);
    return;
  }
  closeModal();
  renderSessions($('#content'));
}

async function deleteSession(id) {
  if (!confirm('确认删除该训练记录？弹药将归还库存。')) return;
  await apiDelete(`/sessions/${id}`);
  renderSessions($('#content'));
}

async function renderAmmo(el) {
  const items = await apiGet('/ammo');
  let rows = '';
  if (items.length === 0) {
    rows = `<tr><td colspan="4" class="empty-state"><div class="empty-state-icon">&#9670;</div><div class="empty-state-text">暂无弹药数据</div></td></tr>`;
  } else {
    items.forEach(a => {
      const rowClass = a.warning ? 'row-warning' : '';
      const stockDisplay = a.warning
        ? `<span style="color:var(--danger);font-weight:700">${a.stock} &#9888;</span>`
        : a.stock;
      rows += `<tr class="${rowClass}">
        <td>${a.id}</td>
        <td><strong>${a.caliber}</strong></td>
        <td>${stockDisplay}</td>
        <td class="actions-cell">
          <div class="ammo-input-group">
            <input type="number" id="ammo-delta-${a.id}" value="50" min="1" max="9999">
            <button class="btn btn-primary btn-sm" onclick="restockAmmo(${a.id})">入库</button>
          </div>
          <button class="btn btn-danger btn-sm" onclick="deleteAmmo(${a.id})">删除</button>
        </td>
      </tr>`;
    });
  }

  el.innerHTML = `
    <h1 class="page-title">弹药库存</h1>
    <div class="toolbar">
      <div style="font-size:13px;color:#999">库存不足50发将显示 &#9888; 警告</div>
      <button class="btn btn-primary" onclick="showAddAmmo()">&#43; 新增弹药类型</button>
    </div>
    <table>
      <thead><tr><th>ID</th><th>口径</th><th>库存（发）</th><th>操作</th></tr></thead>
      <tbody>${rows}</tbody>
    </table>`;
}

async function restockAmmo(id) {
  const delta = parseInt($(`#ammo-delta-${id}`).value);
  if (!delta || delta <= 0) { alert('请输入有效的入库数量'); return; }
  await apiPut(`/ammo/${id}`, { stock_delta: delta });
  renderAmmo($('#content'));
}

async function deleteAmmo(id) {
  if (!confirm('确认删除该弹药类型？')) return;
  await apiDelete(`/ammo/${id}`);
  renderAmmo($('#content'));
}

function showAddAmmo() {
  openModal('新增弹药类型', `
    <form onsubmit="event.preventDefault();addAmmo()">
      <div class="form-group">
        <label>口径</label>
        <input type="text" id="f-ammo-caliber" required placeholder="如：.50 BMG" maxlength="20">
      </div>
      <div class="form-group">
        <label>初始库存（发）</label>
        <input type="number" id="f-ammo-stock" required min="0" value="100">
      </div>
      <div class="form-actions">
        <button type="button" class="btn btn-ghost" onclick="closeModal()">取消</button>
        <button type="submit" class="btn btn-primary">添加</button>
      </div>
    </form>`);
}

async function addAmmo() {
  const body = {
    caliber: $('#f-ammo-caliber').value.trim(),
    stock: parseInt($('#f-ammo-stock').value),
  };
  const res = await apiPost('/ammo', body);
  if (res.error) {
    alert(res.error);
    return;
  }
  closeModal();
  renderAmmo($('#content'));
}

async function renderTrend(el) {
  const students = await apiGet('/students');
  const studentOpts = students.map(s =>
    `<option value="${s.id}">${s.nickname} (${s.id_last_four})</option>`
  ).join('');

  el.innerHTML = `
    <h1 class="page-title">成绩趋势</h1>
    <select class="trend-student-select" id="trend-student" onchange="loadTrend()">
      <option value="">-- 请选择学员 --</option>
      ${studentOpts}
    </select>
    <div class="trend-container" id="trend-container" style="display:none">
      <h3 id="trend-title" style="margin-bottom:16px;color:var(--bg-dark)"></h3>
      <canvas id="trend-canvas"></canvas>
    </div>
    <div id="trend-empty" class="empty-state" style="margin-top:40px">
      <div class="empty-state-icon">&#8593;</div>
      <div class="empty-state-text">请选择学员查看成绩趋势</div>
    </div>`;

  if (window._trendStudentId) {
    const sel = $('#trend-student');
    if (sel) {
      sel.value = window._trendStudentId;
      loadTrend();
    }
    window._trendStudentId = null;
  }
}

function showTrendForStudent(studentId) {
  window._trendStudentId = studentId;
  const sel = $('#trend-student');
  if (sel) {
    sel.value = studentId;
    loadTrend();
  }
}

async function loadTrend() {
  const studentId = $('#trend-student').value;
  if (!studentId) {
    $('#trend-container').style.display = 'none';
    $('#trend-empty').style.display = 'block';
    return;
  }

  const data = await apiGet(`/trend/${studentId}`);
  const container = $('#trend-container');
  const emptyEl = $('#trend-empty');

  if (!data.scores || data.scores.length === 0) {
    container.style.display = 'none';
    emptyEl.innerHTML = `
      <div class="empty-state-icon">&#8593;</div>
      <div class="empty-state-text">该学员暂无训练记录</div>`;
    emptyEl.style.display = 'block';
    return;
  }

  emptyEl.style.display = 'none';
  container.style.display = 'block';

  const s = data.student;
  const licenseText = s.license_type === 'competitive' ? '竞技' :
                       s.license_type === 'hunting' ? '猎用' : '无证体验';
  $('#trend-title').textContent = `${s.nickname}（证件后四位: ${s.id_last_four}，许可: ${licenseText}）— 最近${data.scores.length}次训练`;

  drawTrendChart(data.scores);
}

function drawTrendChart(scores) {
  const canvas = $('#trend-canvas');
  const dpr = window.devicePixelRatio || 1;
  const rect = canvas.parentElement.getBoundingClientRect();
  const w = rect.width - 48;
  const h = 300;
  canvas.width = w * dpr;
  canvas.height = h * dpr;
  canvas.style.width = w + 'px';
  canvas.style.height = h + 'px';

  const ctx = canvas.getContext('2d');
  ctx.scale(dpr, dpr);

  const padL = 50, padR = 30, padT = 20, padB = 50;
  const chartW = w - padL - padR;
  const chartH = h - padT - padB;

  ctx.clearRect(0, 0, w, h);

  const maxScore = 11;
  const gridLines = [0, 2, 4, 6, 8, 10];

  ctx.strokeStyle = '#e0ddd5';
  ctx.lineWidth = 1;
  ctx.font = '12px -apple-system, sans-serif';
  ctx.fillStyle = '#999';
  ctx.textAlign = 'right';

  gridLines.forEach(v => {
    const y = padT + chartH - (v / maxScore) * chartH;
    ctx.beginPath();
    ctx.moveTo(padL, y);
    ctx.lineTo(padL + chartW, y);
    ctx.stroke();
    ctx.fillText(v.toFixed(0), padL - 8, y + 4);
  });

  if (scores.length < 2) {
    const x = padL + chartW / 2;
    const y = padT + chartH - (scores[0].avg_score / maxScore) * chartH;
    ctx.fillStyle = '#D4A843';
    ctx.beginPath();
    ctx.arc(x, y, 6, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = '#1A1A1A';
    ctx.textAlign = 'center';
    ctx.fillText(scores[0].avg_score.toFixed(1), x, y - 12);
    ctx.fillText(scores[0].date, x, padT + chartH + 24);
    return;
  }

  const points = scores.map((s, i) => ({
    x: padL + (i / (scores.length - 1)) * chartW,
    y: padT + chartH - (s.avg_score / maxScore) * chartH,
    score: s.avg_score,
    date: s.date,
  }));

  ctx.beginPath();
  ctx.moveTo(points[0].x, padT + chartH);
  ctx.lineTo(points[0].x, points[0].y);
  for (let i = 1; i < points.length; i++) {
    ctx.lineTo(points[i].x, points[i].y);
  }
  ctx.lineTo(points[points.length - 1].x, padT + chartH);
  ctx.closePath();
  const grad = ctx.createLinearGradient(0, padT, 0, padT + chartH);
  grad.addColorStop(0, 'rgba(212,168,67,0.3)');
  grad.addColorStop(1, 'rgba(212,168,67,0.02)');
  ctx.fillStyle = grad;
  ctx.fill();

  ctx.beginPath();
  ctx.moveTo(points[0].x, points[0].y);
  for (let i = 1; i < points.length; i++) {
    ctx.lineTo(points[i].x, points[i].y);
  }
  ctx.strokeStyle = '#D4A843';
  ctx.lineWidth = 3;
  ctx.lineJoin = 'round';
  ctx.stroke();

  points.forEach(p => {
    ctx.beginPath();
    ctx.arc(p.x, p.y, 5, 0, Math.PI * 2);
    ctx.fillStyle = '#2D3B2D';
    ctx.fill();
    ctx.beginPath();
    ctx.arc(p.x, p.y, 3, 0, Math.PI * 2);
    ctx.fillStyle = '#D4A843';
    ctx.fill();

    ctx.fillStyle = '#1A1A1A';
    ctx.font = 'bold 12px -apple-system, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(p.score.toFixed(1), p.x, p.y - 12);
  });

  ctx.fillStyle = '#888';
  ctx.font = '11px -apple-system, sans-serif';
  ctx.textAlign = 'center';
  points.forEach(p => {
    ctx.fillText(p.date, p.x, padT + chartH + 20);
  });
}

function openModal(title, bodyHTML) {
  $('#modal-title').textContent = title;
  $('#modal-body').innerHTML = bodyHTML;
  $('#modal-overlay').classList.remove('hidden');
}

function closeModal() {
  $('#modal-overlay').classList.add('hidden');
}

document.addEventListener('keydown', e => {
  if (e.key === 'Escape') closeModal();
});

document.addEventListener('click', e => {
  if (e.target.id === 'modal-overlay') closeModal();
});
