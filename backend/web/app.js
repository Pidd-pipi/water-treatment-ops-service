async function loadUnits() {
  const response = await fetch('/api/tanks');
  const data = await response.json();
  document.querySelector('#tanks').innerHTML = data.tanks.map((tank) =>
    `<li>${tank.id} · ${tank.name} · ${tank.capacity_m3_per_hour} m³/h · ${tank.mode}</li>`).join('');
}
async function loadRecords() {
  const response = await fetch('/api/ops/records');
  const data = await response.json();
  document.querySelector('#records').innerHTML = data.items.map((item) =>
    `<li>${item.id} · ${item.subject} · ${item.status} · ${item.priority}</li>`).join('');
}
async function loadTelemetry() {
  const response = await fetch('/api/ops/telemetry');
  const data = await response.json();
  const units = Object.entries(data.units || {});
  document.querySelector('#telemetry').innerHTML = units.map(([unit, metrics]) =>
    `<li>${unit}: ${Object.entries(metrics).map(([metric, agg]) => `${metric}=${agg.latest}`).join(', ')}</li>`).join('');
}
async function loadAlerts() {
  const response = await fetch('/api/ops/alerts/active-count');
  const data = await response.json();
  document.querySelector('#alerts').innerHTML = `<li>未确认告警：${data.active}</li>`;
}
document.querySelector('#refresh').addEventListener('click', loadUnits);
document.querySelector('#loadRecords').addEventListener('click', loadRecords);
document.querySelector('#loadTelemetry').addEventListener('click', loadTelemetry);
document.querySelector('#loadAlerts').addEventListener('click', loadAlerts);
loadUnits();
