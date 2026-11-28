// Разбор записей биометрии: выбор последнего значения по типу метрики.
// Используется экранами Home и Body, чтобы не дублировать логику.
export const createBiometrics = (records = []) => {
  const recordType = (r) =>
    String(r.metric_type ?? r.metricType ?? r.type ?? '').toLowerCase();

  const recordValue = (r) => {
    const v = r.value ?? r.Value;
    return typeof v === 'number' ? v : Number.parseFloat(v);
  };

  const recordTime = (r) => {
    const raw = r.timestamp ?? r.measured_at ?? r.date ?? r.Timestamp;
    const ms = raw ? new Date(raw).getTime() : 0;
    return Number.isFinite(ms) ? ms : 0;
  };

  const latestOf = (...types) => {
    let best = null;
    let bestTime = -1;
    for (const r of records) {
      const rt = recordType(r);
      if (!types.some((tt) => rt === tt || rt.includes(tt))) continue;
      const tm = recordTime(r);
      if (tm >= bestTime) {
        bestTime = tm;
        best = recordValue(r);
      }
    }
    return best;
  };

  const fmt = (v, digits = 0) => {
    if (v == null || Number.isNaN(v)) return '—';
    return Number(v).toFixed(digits).replace(/\.0+$/, '');
  };

  return { latestOf, fmt };
};
