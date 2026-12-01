'use strict';
const $ = id => document.getElementById(id);
const canvas = $('board'), ctx = canvas.getContext('2d');
const colors = ['#8ce1d0','#fa9079'];
const direction = {up:[0,-1],down:[0,1],left:[-1,0],right:[1,0]};
let mode='play', action='move', replay=null, duelReplay=null, frameIndex=0, timer=null, lastFrame=null, animation=0;
let match = null;
const pendingClosures = new Set();
let capabilities = null;
let previewTimer = null;
let previewRequest = null;
const liveSpeed = $('live-speed');
const sides = ['A', 'B'];
const selectors = sides.map((_, side) => $('player-' + side));
const humanOptions = selectors.map(select => select.querySelector('option[value="human"]'));
const seedInput = $('seed');
const playerNames = {human: 'Человек', student: 'Ваш бот', api: 'API-программа'};
const studentHint = 'Реализуй NewBot в student.go и перезапусти cmd/arena serve.';
const apiHint = 'Для игры по API реализуй сервер и клиент (см. README), затем перезапусти cmd/arena serve.';
const reducedMotion=window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const botDescriptions = new Map([
  ['baseline', 'Базовый бот держит маяк, атакует по прямой и восстанавливает заряд, когда его мало.'],
  ['random', 'Выбирает случайное действие из доступных. Подходит для первой тренировки.'],
]);
const rulesDialog = $('rules-dialog');
const ruleSteps = [...rulesDialog.querySelectorAll('[data-rule-step]')];
let ruleStep = 0;

function showRuleStep(index) {
  ruleStep = index;
  const isLast = index === ruleSteps.length - 1;
  ruleSteps.forEach((step, i) => { step.hidden = i !== index; });
  $('rules-progress').textContent = `Шаг ${index + 1} из ${ruleSteps.length}`;
  $('rules-back').hidden = index === 0;
  $('rules-next').textContent = isLast ? 'Играть' : 'Дальше';
  return ruleSteps[index].querySelector('h3');
}

function openRules() {
  if (rulesDialog.open) return;
  stop();
  const heading = showRuleStep(0);
  rulesDialog.showModal();
  heading.focus({preventScroll: true});
}

$('show-rules').addEventListener('click', openRules);
$('rules-skip').addEventListener('click', () => rulesDialog.close());
$('rules-back').addEventListener('click', () => showRuleStep(ruleStep - 1).focus());
$('rules-next').addEventListener('click', () => {
  if (ruleStep === ruleSteps.length - 1) {
    rulesDialog.close();
    return;
  }
  showRuleStep(ruleStep + 1).focus();
});
rulesDialog.addEventListener('close', () => {
  $('show-rules').focus({preventScroll: true});
});

function status(text=''){ $('status').textContent=text; }
async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) {
    const body = await response.text();
    let message = body;
    try { message = JSON.parse(body).message || body; } catch {}
    const error = new Error(message.trim() || `HTTP ${response.status}`);
    error.status = response.status;
    throw error;
  }
  if (response.status !== 202 && response.status !== 204) return response.json();
}

function post(path, body, signal, token) {
  const headers = {'Content-Type': 'application/json'};
  if (token) headers.Authorization = 'Bearer ' + token;
  return request(path, {method: 'POST', headers, body: JSON.stringify(body), signal});
}

function stop(){clearInterval(timer);timer=null;$('autoplay').textContent='▶ Смотреть';}
function setMode(next){
  stop();
  cancelPreview();
  mode=next;
  document.querySelectorAll('[data-mode]').forEach(b=>{
    const active=b.dataset.mode===mode;
    b.classList.toggle('active',active);
    b.setAttribute('aria-pressed',String(active));
  });
  $('play-controls').hidden=mode!=='play';$('replay-controls').hidden=mode!=='replay';
  $('mode-label').textContent=mode==='play'?'ДУЭЛЬ':'ПОВТОР ДУЭЛИ';
  if(mode==='replay' && replay) {
    frameIndex=Math.min(frameIndex,replay.frames.length-1);
    render();
  } else if(mode==='play' && match?.displayIndex >= 0) {
    presentFrame(match, match.displayIndex);
  } else {
    clearBoard();
    if (mode === 'play') previewBoard();
  }
  controls();
}

function settings() {
  const raw = seedInput.value.trim();
  const seed = Number(raw);
  return {
    players: selectors.map(select => select.value),
    seed: /^-?[0-9]+$/.test(raw) && Number.isSafeInteger(seed) ? seed : null,
  };
}

function setupError(players, seed) {
  if (seed === null) return 'Введите целое число от −9 007 199 254 740 991 до 9 007 199 254 740 991.';
  if (players.every(player => player === 'human')) return 'Только одна сторона может играть из браузера.';
  if (players.includes('api') && !capabilities.api) return apiHint;
  if (players.includes('student') && !capabilities.student_bot) return studentHint;
  return '';
}

function updateSetup(changed = selectors[1]) {
  const {players, seed} = settings();
  humanOptions.forEach((option, side) => { option.disabled = players[1-side] === 'human'; });
  const error = capabilities ? setupError(players, seed) : '';
  $('setup-hint').textContent = error || (players.includes('api') ?
    'URL и токен появятся после запуска дуэли.' : botDescriptions.get(changed.value) || '');
  $('start-duel').disabled = !capabilities || Boolean(error);
}

function cancelPreview() {
  clearTimeout(previewTimer);
  previewRequest?.abort();
  previewRequest = null;
}

function previewBoard(delay = 0) {
  cancelPreview();
  if (mode !== 'play' || match) return;
  const {seed} = settings();
  if (seed === null) {
    clearBoard();
    return;
  }

  if (delay) previewTimer = setTimeout(() => loadPreview(seed), delay);
  else loadPreview(seed);
}

async function loadPreview(seed) {
  const controller = new AbortController();
  previewRequest = controller;
  try {
    const state = await request('/ui/preview?seed=' + seed, {signal: controller.signal});
    if (previewRequest !== controller || mode !== 'play' || match) return;
    $('turn-label').textContent = 'КАРТА';
    $('seed-label').textContent = 'MAP / ' + state.seed;
    draw({state}, null, 1);
  } catch (error) {
    if (previewRequest === controller) status('Не удалось показать карту. ' + error.message);
  } finally {
    if (previewRequest === controller) previewRequest = null;
  }
}

function apiField(parent, caption, value) {
  const label = document.createElement('label');
  const input = document.createElement('input');
  input.type = 'text';
  input.readOnly = true;
  input.value = value;
  input.addEventListener('focus', () => input.select());
  label.append(caption, input);
  parent.append(label);
  return input;
}

function shellArgument(value) {
  if (/^[A-Za-z0-9_.\/:=+-]+$/.test(value)) return value;
  return "'" + value.replaceAll("'", "'\"'\"'") + "'";
}

function showAPIAccess(current) {
  const container = $('api-access');
  container.replaceChildren();
  current?.players.forEach((player, side) => {
    if (player !== 'api') return;
    const url = new URL(current.path, location.origin).href;
    const token = current.tokens[side];
    const command = 'go run ./2026-Exam-01-GopherArena/gopherarena/cmd/arena remote --url ' +
      shellArgument(url) + ' --token ' + shellArgument(token);
    const fields = document.createElement('fieldset');
    const legend = document.createElement('legend');
    legend.textContent = 'Сторона ' + sides[side];
    fields.append(legend);
    apiField(fields, 'URL игры', url);
    apiField(fields, 'Токен стороны', token);
    const commandInput = apiField(fields, 'Команда из корня репозитория', command);
    const copy = document.createElement('button');
    copy.type = 'button';
    copy.textContent = 'Копировать команду';
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(command);
        copy.textContent = 'Команда скопирована';
      } catch {
        commandInput.focus();
        commandInput.select();
      }
    });
    fields.append(copy);
    container.append(fields);
  });
  container.hidden = !container.children.length;
}

function cleanupDuel(current) {
  // A finished API game remains readable so remote programs can get its outcome.
  if (!current.path || current.snapshot?.state.finished) return;
  pendingClosures.add(current);
  tryCleanup(current);
}

async function tryCleanup(current) {
  if (current.cleanupInFlight) return;
  current.cleanupInFlight = true;
  const headers = current.api ? {Authorization: 'Bearer ' + current.tokens[0]} : {};
  try {
    await request(current.path, {method: 'DELETE', headers, keepalive: true});
    pendingClosures.delete(current);
  } catch (error) {
    if (error.status === 404 || error.status === 410) pendingClosures.delete(current);
    else if (match === current) status('Не удалось завершить дуэль на сервере. ' + error.message);
  } finally {
    current.cleanupInFlight = false;
  }
}

function retryClosures() {
  pendingClosures.forEach(tryCleanup);
}

function finishDuel(current, message = '') {
  if (match !== current || current.finished) return;
  current.finished = true;
  current.controller.abort();
  clearPlaybackTimer(current);
  showAPIAccess();
  status(message);
  controls();
  cleanupDuel(current);
}

async function startDuel({players, seed}) {
  if (mode !== 'play' || !capabilities || (match && !match.finished) || setupError(players, seed)) return;
  retryClosures();
  cancelPreview();
  status();
  clearBoard();
  const current = {
    players,
    seed,
    api: players.includes('api'),
    displayIndex: -1,
    controller: new AbortController(),
  };
  match = current;
  controls();

  const signal = current.controller.signal;
  try {
    // Keep creation alive through a Stop click to obtain the ID for DELETE.
    const created = current.api ?
      await post('/api/games', {seed}) :
      await post('/ui/local', {seed, players});
    current.id = created.id;
    current.path = (current.api ? '/api/games/' : '/ui/local/') + encodeURIComponent(created.id);
    current.tokens = created.tokens;
    if (current.finished) {
      cleanupDuel(current);
      return;
    }

    const snapshot = current.api ? await request(current.path, {signal}) : created;
    if (current.finished) return;

    duelReplay = {
      version: snapshot.state.version,
      names: players.map(player => playerNames[player] || player),
      frames: [],
    };
    showSnapshot(current, snapshot);
    if (current.finished) return;
    if (current.api) {
      showAPIAccess(current);
      pollGame(current);
      players.forEach((player, side) => {
        if (player !== 'api' && player !== 'human') runAPIBot(current, player, side);
      });
    }
  } catch (error) {
    finishDuel(current, error.message);
  }
}

function outcome(state) {
  return {
    id: 0,
    seed: state.seed,
    winner: state.winner,
    reason: state.reason || '',
    turns: state.turn,
    scores: state.fighters.map(fighter => fighter.score),
  };
}

function showSnapshot(current, snapshot) {
  const previous = current.snapshot;
  const state = snapshot.state;
  const newTurn = !previous || previous.state.turn !== state.turn;
  const justFinished = state.finished && !previous?.state.finished;
  if (!newTurn && current.api && !state.finished) {
    snapshot.submitted = snapshot.submitted.map((sent, i) => sent || previous.submitted[i]);
  }
  current.snapshot = snapshot;
  if (newTurn || justFinished) {
    const frame = {state, actions: snapshot.last_actions, events: snapshot.events};
    if (newTurn) duelReplay.frames.push(frame);
    else duelReplay.frames[duelReplay.frames.length - 1] = frame;
    duelReplay.result = outcome(state);

    const latest = duelReplay.frames.length - 1;
    if (!current.api || !automatic(current) || current.displayIndex < 0 ||
        justFinished && current.displayIndex === latest) {
      presentFrame(current, latest, newTurn);
    }
  }
  if (state.finished && current.displayIndex === duelReplay.frames.length - 1) finishDuel(current);
  else {
    controls();
    schedulePlayback(current);
  }
}

function presentFrame(current, index, animate = false) {
  const previous = duelReplay.frames[current.displayIndex];
  current.displayIndex = index;
  if (mode !== 'play') return;
  replay = duelReplay;
  lastFrame = animate ? previous : null;
  frameIndex = index;
  render(Boolean(lastFrame));
}

async function pollGame(current) {
  try {
    while (!current.finished && !current.snapshot.state.finished) {
      const turn = current.snapshot.state.turn;
      const snapshot = await request(`${current.path}?after_turn=${turn}`, {signal: current.controller.signal});
      if (current.finished) return;
      showSnapshot(current, snapshot);
    }
  } catch (error) {
    finishDuel(current, error.message);
  }
}

async function runAPIBot(current, bot, side) {
  try {
    await post('/ui/run-bot', {id: current.id, bot}, current.controller.signal, current.tokens[side]);
  } catch (error) {
    if (!current.snapshot?.state.finished) finishDuel(current, error.message);
  }
}

function automatic(current) {
  return current && !current.players.includes('human');
}

function canAdvance(current) {
  if (!automatic(current) || !current.snapshot || current.finished || current.pending) return false;
  return current.api ? current.displayIndex + 1 < duelReplay.frames.length : !current.snapshot.state.finished;
}

function clearPlaybackTimer(current) {
  clearTimeout(current.turnTimer);
  current.turnTimer = null;
}

function schedulePlayback(current) {
  if (!canAdvance(current) || current.paused || current.turnTimer) return;
  current.turnTimer = setTimeout(() => {
    current.turnTimer = null;
    advancePlayback(current);
  }, Number(liveSpeed.value));
}

async function advancePlayback(current) {
  if (!canAdvance(current)) return;
  if (current.api) {
    presentFrame(current, current.displayIndex + 1, true);
    if (duelReplay.frames[current.displayIndex].state.finished) finishDuel(current);
    else controls();
  } else {
    await localRound(current, {turn: current.snapshot.state.turn});
  }
  schedulePlayback(current);
}

function hasBufferedResult(current) {
  return Boolean(current?.api && !current.finished && current.snapshot?.state.finished &&
    current.displayIndex < duelReplay.frames.length - 1);
}

function showFinal() {
  if (!hasBufferedResult(match)) return;
  presentFrame(match, duelReplay.frames.length - 1);
  finishDuel(match);
}

function togglePlayback() {
  if (!automatic(match) || !match.snapshot || match.finished) return;
  match.paused = !match.paused;
  clearPlaybackTimer(match);
  controls();
  schedulePlayback(match);
}

async function localRound(current, command) {
  current.pending = true;
  controls();
  try {
    const snapshot = await post(current.path, command, current.controller.signal);
    if (!current.finished) showSnapshot(current, snapshot);
  } catch (error) {
    finishDuel(current, error.message);
  } finally {
    current.pending = false;
    controls();
  }
}

function activeHuman() {
  if (!match?.snapshot || match.finished) return -1;
  return match.players.findIndex((player, i) => player === 'human' && (!match.api || !match.snapshot.submitted[i]));
}

function controls() {
  const player = activeHuman();
  const active = Boolean(match && !match.finished);
  const showingResult = hasBufferedResult(match);
  $('play-inputs').hidden = !active || !match.snapshot || !match.players.includes('human');
  $('live-playback').hidden = !active || !automatic(match);
  $('live-toggle').disabled = !match?.snapshot;
  $('live-toggle').textContent = match?.paused ? '▶ Продолжить' : 'Ⅱ Пауза';
  $('live-toggle').title = match?.api ? 'Пауза только для просмотра. Дуэль по API продолжается.' : '';
  $('live-step').disabled = !match?.paused || !canAdvance(match);
  $('start-duel').hidden = Boolean(match);
  $('end-duel').hidden = !active || showingResult;
  $('show-final').hidden = !showingResult;
  $('rematch').hidden = !match?.finished;
  $('setup-duel').hidden = !match?.finished;
  $('setup-hint').hidden = Boolean(match);
  [...selectors, seedInput].forEach(field => { field.disabled = Boolean(match); });

  let prompt = 'НАСТРОЙКА ДУЭЛИ';
  if (match?.finished) {
    const state = match.snapshot?.state;
    prompt = state?.finished && state.reason !== 'stopped' ? 'ДУЭЛЬ ЗАВЕРШЕНА' : 'ДУЭЛЬ ОСТАНОВЛЕНА';
  }
  else if (showingResult) prompt = 'Партия завершена на сервере, идёт показ ходов';
  else if (match && !match.snapshot) prompt = 'ЗАПУСК ДУЭЛИ…';
  else if (player !== -1) prompt = `ХОД СТОРОНЫ ${sides[player]}`;
  else if (active) prompt = 'ОЖИДАНИЕ ХОДА';
  $('player-prompt').textContent = prompt;
  document.querySelectorAll('[data-action],[data-direction],[data-simple]').forEach(b => {
    b.disabled = player === -1 || match.pending;
  });
}

function clearBoard() {
  cancelAnimationFrame(animation);
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  $('turn-label').textContent = 'ХОД —';
  $('seed-label').textContent = '';
  $('fighters').hidden = true;
  $('log-card').hidden = true;
  $('winner-banner').hidden = true;
}
function eventText(e){
  const name=replay.names[e.player]||'Арена';
  const arrows={up:'↑',down:'↓',left:'←',right:'→'};
  const label={move:'шаг',dash:'рывок',shoot:'выстрел',strike:'удар'}[e.kind];
  if(label)return `${name} · ${label} ${arrows[e.text]||''}`;
  if(e.kind==='damage')return `${name} · −${e.text} здоровья`;
  if(e.kind==='control')return `${name} забирает маяк · +1 очко`;
  if(e.kind==='storm')return `Шторм накрывает ${name} · −2 здоровья`;
  if(e.kind==='rest')return `${name} восстанавливает заряд · +3`;
  if(e.kind==='guard')return `${name} поднимает защиту`;
  if(e.kind==='collision')return `${name} · столкновение, движение отменено`;
  if(e.kind==='wait')return `${name} · ${e.text==='not enough energy'?'не хватило заряда':e.text==='blocked path'?'путь перекрыт':'ожидание'}`;
  return e.text;
}
function frameLog(frame) {
  if (frame.events?.length) return frame.events.slice().reverse().map(eventText);
  const names = {move:'шаг', dash:'рывок', shoot:'выстрел', strike:'удар', rest:'заряд', guard:'защита', wait:'ожидание'};
  const arrows = {up:'↑', down:'↓', left:'←', right:'→'};
  return (frame.actions || []).flatMap((action, side) => {
    const label = names[action.kind];
    if (!label) return [];
    const arrow = arrows[action.direction];
    return [replay.names[side] + ' · ' + label + (arrow ? ' ' + arrow : '')];
  });
}
async function play(kind, direction) {
  const side = activeHuman();
  const current = match;
  if (mode !== 'play' || side === -1 || current.pending) return;
  const turn = current.snapshot.state.turn;
  const action = direction ? {kind, direction} : {kind};
  status();
  if (!current.api) {
    await localRound(current, {turn, action});
    return;
  }

  current.pending = true;
  controls();
  try {
    await post(current.path + '/actions', {turn, action}, current.controller.signal, current.tokens[side]);
    if (!current.finished && current.snapshot.state.turn === turn) current.snapshot.submitted[side] = true;
  } catch (error) {
    if (!current.finished && error.status !== 409 && error.status !== 410) {
      status(error.message);
    }
  } finally {
    current.pending = false;
    controls();
  }
}
function adopt(data){validateReplay(data);replay=data;lastFrame=null;frameIndex=0;setMode('replay');status();}
function validateReplay(r){
  if(!r||r.version!=='gopher-arena-v2'||!Array.isArray(r.frames)||r.frames.length<1||r.frames.length>121||!Array.isArray(r.names)||r.names.length!==2||r.names.some(n=>typeof n!=='string'||n.length>100))throw new Error('Нужен повтор Gopher Arena v2 (до 120 ходов).');
  for(const frame of r.frames){
    const s=frame.state;
    if(!s||s.version!==r.version||s.width!==11||s.height!==11||!Number.isInteger(s.turn)||s.turn<0||s.turn>120||!Array.isArray(s.walls)||s.walls.length>121||!Array.isArray(s.beacons)||s.beacons.length!==3||!Number.isInteger(s.active_beacon)||s.active_beacon<0||s.active_beacon>2||!Array.isArray(s.fighters)||s.fighters.length!==2||!Number.isInteger(s.storm_inset)||s.storm_inset< -1||s.storm_inset>2)throw new Error('Повтор содержит некорректное поле.');
    const points=[...s.walls,...s.beacons,...s.fighters.map(f=>f.position)];
    if(points.some(p=>!p||!Number.isInteger(p.x)||!Number.isInteger(p.y)||p.x<0||p.y<0||p.x>10||p.y>10))throw new Error('Некорректные координаты в повторе.');
    if(s.fighters.some(f=>!Number.isInteger(f.hp)||f.hp< -100||f.hp>12||!Number.isInteger(f.energy)||f.energy<0||f.energy>6||!Number.isInteger(f.score)||f.score<0||f.score>120))throw new Error('Некорректное состояние бойца.');
    if(frame.events && (!Array.isArray(frame.events)||frame.events.length>40||frame.events.some(e=>typeof e.text!=='string'||e.text.length>1000)))throw new Error('Некорректные события в повторе.');
    if(frame.actions && (!Array.isArray(frame.actions)||frame.actions.length!==2||frame.actions.some(a=>!a||typeof a.kind!=='string'||a.kind.length>20)))throw new Error('Некорректные действия в повторе.');
  }
}
function render(animate=false){
  if(!replay)return;const f=replay.frames[frameIndex],s=f.state;
  $('fighters').hidden=false;$('log-card').hidden=false;
  $('turn-label').textContent=`ХОД ${String(s.turn).padStart(3,'0')} / ${s.max_turns}`;$('seed-label').textContent=`MAP / ${s.seed}`;
  $('scrubber').max=replay.frames.length-1;$('scrubber').value=frameIndex;
  for(let i=0;i<2;i++){
    const fighter=s.fighters[i];$('name-'+i).textContent=replay.names[i].toUpperCase();$('score-'+i).textContent=`${fighter.score} ОЧК.`;
    $('hp-'+i).textContent=`${Math.max(0,fighter.hp)} / 12`;$('hpbar-'+i).style.width=`${Math.max(0,fighter.hp)/12*100}%`;
    $('energy-'+i).replaceChildren();for(let j=0;j<6;j++){const el=document.createElement('i');if(j<fighter.energy)el.className='filled';$('energy-'+i).append(el);}
  }
  $('beacon-countdown').textContent=`ЦЕЛЬ ↻ ЧЕРЕЗ ${12-s.turn%12}`;
  const log=$('event-log');log.replaceChildren();
  const recent=replay.frames.slice(Math.max(1,frameIndex-3),frameIndex+1).reverse();
  for (const frame of recent) {
    for (const message of frameLog(frame)) {
      const row = document.createElement('p');
      const turn = document.createElement('span');
      turn.className = 'event-turn';
      turn.textContent = String(frame.state.turn).padStart(3, '0');
      row.append(turn, document.createTextNode(message));
      log.append(row);
    }
  }
  if(!log.children.length){const p=document.createElement('p');p.className='empty-log';p.textContent=s.turn?'Тишина перед следующим ходом.':'Дуэль началась.';log.append(p);}
  const banner=$('winner-banner');banner.hidden=!s.finished;
  if (s.finished) {
    banner.textContent = s.reason === 'stopped' ? 'ДУЭЛЬ ОСТАНОВЛЕНА' :
      s.winner < 0 ? 'НИЧЬЯ' : `${replay.names[s.winner].toUpperCase()} ЗАБИРАЕТ АРЕНУ`;
    stop();
  }
  cancelAnimationFrame(animation);
  if(animate&&!reducedMotion){const start=performance.now();function tick(now){const t=Math.min(1,(now-start)/220);draw(f,lastFrame,t);if(t<1)animation=requestAnimationFrame(tick);}animation=requestAnimationFrame(tick);}
  else draw(f,null,1);
}
function rounded(x,y,w,h,r,fill,stroke){ctx.beginPath();ctx.roundRect(x,y,w,h,r);if(fill){ctx.fillStyle=fill;ctx.fill();}if(stroke){ctx.strokeStyle=stroke;ctx.stroke();}}
function gopher(x,y,color,guard,hp,t){
  ctx.save();ctx.translate(x,y);if(hp<=0)ctx.globalAlpha=.35;
  ctx.fillStyle='#0b1118';ctx.beginPath();ctx.ellipse(0,19,22,8,0,0,Math.PI*2);ctx.fill();
  if(guard){ctx.strokeStyle=color;ctx.lineWidth=2;ctx.setLineDash([6,4]);ctx.beginPath();ctx.arc(0,0,27,0,Math.PI*2);ctx.stroke();ctx.setLineDash([]);}
  ctx.fillStyle=color;ctx.beginPath();ctx.arc(-14,-18,7,0,Math.PI*2);ctx.arc(14,-18,7,0,Math.PI*2);ctx.fill();
  rounded(-18,-19,36,42,13,color);ctx.fillStyle='#233333';ctx.beginPath();ctx.arc(-8,-7,6,0,Math.PI*2);ctx.arc(8,-7,6,0,Math.PI*2);ctx.fill();
  ctx.fillStyle='#fff5df';ctx.beginPath();ctx.arc(-9,-9,2,0,Math.PI*2);ctx.arc(7,-9,2,0,Math.PI*2);ctx.fill();
  ctx.fillStyle='#1b292b';ctx.beginPath();ctx.ellipse(0,4,5,3,0,0,Math.PI*2);ctx.fill();rounded(-5,9,4,7,1,'#fff4dd');rounded(1,9,4,7,1,'#fff4dd');
  rounded(-19,17,11,7,3,'#48736a');rounded(8,17,11,7,3,'#48736a');ctx.restore();
}
function draw(frame,previous,t){
  const s=frame.state,size=60;ctx.clearRect(0,0,660,660);
  for(let y=0;y<11;y++){for(let x=0;x<11;x++){
    ctx.fillStyle=(x+y)%2?'#222a2b':'#202729';ctx.fillRect(x*size,y*size,size,size);
    ctx.strokeStyle='#313a3850';ctx.lineWidth=1;ctx.strokeRect(x*size+.5,y*size+.5,size-1,size-1);
    if((x*19+y*13+s.seed)%7===0){ctx.fillStyle='#39433b';ctx.fillRect(x*size+11,y*size+43,2,2);ctx.fillRect(x*size+15,y*size+39,1,1);}
    if(s.storm_inset>=0&&(x<=s.storm_inset||y<=s.storm_inset||x>=10-s.storm_inset||y>=10-s.storm_inset)){
      ctx.fillStyle='#893a6044';ctx.fillRect(x*size,y*size,size,size);ctx.strokeStyle='#ab526650';ctx.beginPath();ctx.moveTo(x*size,y*size+size);ctx.lineTo(x*size+size,y*size);ctx.stroke();
    }
  }}
  for(const p of s.walls){ctx.lineWidth=1;rounded(p.x*size+6,p.y*size+8,48,47,6,'#121919');rounded(p.x*size+5,p.y*size+4,50,45,5,'#46504b','#667166');ctx.fillStyle='#667569';ctx.fillRect(p.x*size+12,p.y*size+11,34,2);ctx.strokeStyle='#313b35';ctx.beginPath();ctx.moveTo(p.x*size+26,p.y*size+17);ctx.lineTo(p.x*size+31,p.y*size+25);ctx.lineTo(p.x*size+29,p.y*size+33);ctx.stroke();}
  s.beacons.forEach((p,i)=>{const x=p.x*size+30,y=p.y*size+30,active=i===s.active_beacon;ctx.save();ctx.translate(x,y);if(active){ctx.fillStyle='#e8f18c11';ctx.fillRect(-89,-29,178,58);ctx.fillRect(-29,-89,58,178);ctx.strokeStyle='#e8f18c55';ctx.strokeRect(-25,-25,50,50);ctx.shadowColor='#e8f18c';ctx.shadowBlur=15;}ctx.rotate(Math.PI/4);rounded(-10,-10,20,20,3,active?'#e8f18c':'#414e42');ctx.shadowBlur=0;ctx.rotate(-Math.PI/4);ctx.fillStyle=active?'#394127':'#748277';ctx.font='bold 10px monospace';ctx.textAlign='center';ctx.fillText(active?'⚡':String(i+1),0,4);ctx.restore();});
  if(previous&&t<1){for(let i=0;i<2;i++){const a=frame.actions?.[i],d=direction[a?.direction];if(a?.kind==='shoot'&&d){const p=s.fighters[i].position;ctx.strokeStyle=colors[i];ctx.lineWidth=4*(1-t)+1;ctx.globalAlpha=1-t;ctx.shadowBlur=15;ctx.shadowColor=colors[i];ctx.beginPath();ctx.moveTo(p.x*size+30,p.y*size+30);ctx.lineTo((p.x+d[0]*4)*size+30,(p.y+d[1]*4)*size+30);ctx.stroke();ctx.globalAlpha=1;ctx.shadowBlur=0;}}}
  for(let i=0;i<2;i++){const f=s.fighters[i],p=f.position,old=previous?.state.fighters[i].position||p;const smooth=t*t*(3-2*t);const x=(old.x+(p.x-old.x)*smooth)*size+30,y=(old.y+(p.y-old.y)*smooth)*size+28;gopher(x,y,colors[i],frame.actions?.[i]?.kind==='guard',f.hp,t);ctx.fillStyle=colors[i];ctx.font='bold 9px monospace';ctx.textAlign='center';ctx.fillText(i===0?'A':'B',x,y-30);}
}
function step(delta){if(!replay)return;lastFrame=replay.frames[frameIndex];frameIndex=Math.max(0,Math.min(replay.frames.length-1,frameIndex+delta));render(delta===1);}
function auto(){if(timer){stop();return;}if(!replay)return;if(frameIndex===replay.frames.length-1)frameIndex=0;$('autoplay').textContent='Ⅱ Пауза';timer=setInterval(()=>{if(frameIndex>=replay.frames.length-1){stop();return;}step(1);},Number($('speed').value));}
document.querySelectorAll('[data-mode]').forEach(b=>b.addEventListener('click',()=>setMode(b.dataset.mode)));
document.querySelectorAll('[data-action]').forEach(b=>b.addEventListener('click',()=>{
  action=b.dataset.action;
  document.querySelectorAll('[data-action]').forEach(el=>{
    el.classList.toggle('selected',el===b);
    el.setAttribute('aria-pressed',String(el===b));
  });
}));
document.querySelectorAll('[data-direction]').forEach(b=>b.addEventListener('click',()=>play(action,b.dataset.direction)));
document.querySelectorAll('[data-simple]').forEach(b=>b.addEventListener('click',()=>play(b.dataset.simple)));
$('start-duel').addEventListener('click', () => startDuel(settings()));
$('end-duel').addEventListener('click', () => {
  if (!match || match.finished || hasBufferedResult(match) || !window.confirm('Завершить текущую дуэль?')) return;
  finishDuel(match);
  retryClosures();
});
$('show-final').addEventListener('click', showFinal);
$('rematch').addEventListener('click', () => {
  if (match?.finished) startDuel(match);
});
$('setup-duel').addEventListener('click', () => {
  if (!match?.finished) return;
  retryClosures();
  match = null;
  status();
  clearBoard();
  updateSetup();
  controls();
  previewBoard();
  selectors[0].focus();
});
selectors.forEach(select => select.addEventListener('change', () => {
  retryClosures();
  updateSetup(select);
}));
seedInput.addEventListener('input', () => {
  retryClosures();
  updateSetup();
  previewBoard(160);
});
seedInput.addEventListener('change', () => {
  retryClosures();
  updateSetup();
  previewBoard();
});
$('live-toggle').addEventListener('click', togglePlayback);
$('live-step').addEventListener('click', () => {
  if (match?.paused) advancePlayback(match);
});
liveSpeed.addEventListener('change', () => {
  if (!match) return;
  clearPlaybackTimer(match);
  schedulePlayback(match);
});
window.addEventListener('pagehide', () => {
  cancelPreview();
  if (match) finishDuel(match);
  retryClosures();
});
$('back').addEventListener('click',()=>{stop();step(-1);});$('next').addEventListener('click',()=>{stop();step(1);});$('autoplay').addEventListener('click',auto);
$('scrubber').addEventListener('input',()=>{stop();frameIndex=Number($('scrubber').value);render();});$('speed').addEventListener('change',()=>{if(timer){stop();auto();}});
$('demo-replay').addEventListener('click', async () => {
  try {
    adopt(await request('/api/replay?file=demo.json'));
  } catch (error) {
    status(error.status === 404 ? 'Показательный бой ещё не записан. Можно открыть свой replay.json.' : error.message);
  }
});
$('replay-file').addEventListener('change',async e=>{const file=e.target.files[0];if(!file)return;if(file.size>4*1024*1024){status('Повтор должен быть меньше 4 МБ.');return;}try{adopt(JSON.parse(await file.text()));}catch(err){status(err.message);}});
$('download-replay').addEventListener('click',()=>{if(!replay)return;const url=URL.createObjectURL(new Blob([JSON.stringify(replay,null,2)],{type:'application/json'}));const a=document.createElement('a');a.href=url;a.download='gopher-arena-replay.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);});
document.addEventListener('keydown',e=>{
  if(rulesDialog.open||e.altKey||e.ctrlKey||e.metaKey||['INPUT','SELECT','TEXTAREA'].includes(e.target.tagName))return;
  const d={ArrowUp:'up',ArrowDown:'down',ArrowLeft:'left',ArrowRight:'right'}[e.key];
  if(d&&mode==='play'){e.preventDefault();play(action,d);}
  if(mode==='replay'&&(d==='left'||d==='right')){e.preventDefault();stop();step(d==='left'?-1:1);}
  if(e.key===' '&&!e.target.closest?.('button,a')){
    e.preventDefault();
    if(mode==='replay')auto();
    else if (automatic(match)) togglePlayback();
    else play('guard');
  }
  if(e.key.toLowerCase()==='r'&&mode==='play')play('rest');
});

openRules();
controls();
previewBoard();

(async () => {
  try {
    capabilities = await request('/ui/capabilities');
    updateSetup();
  } catch (error) {
    status('Не удалось открыть арену: ' + error.message);
  }
})();
