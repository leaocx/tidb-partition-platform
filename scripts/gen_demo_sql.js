const fs = require('fs');
const path = require('path');

function addDays(dateStr, days) {
  const d = new Date(dateStr + 'T00:00:00Z');
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}
function ymd(d) { return d.toISOString().slice(0, 10); }
function dayName(dateStr) { return 'p' + dateStr.replace(/-/g, ''); }
function epochShanghai(dateStr) {
  return Math.floor(new Date(dateStr + 'T00:00:00+08:00').getTime() / 1000);
}

const lines = [];
lines.push('-- Demo data for TiDB partition cleanup platform');
lines.push('DROP DATABASE IF EXISTS db1;');
lines.push('DROP DATABASE IF EXISTS db2;');
lines.push('DROP DATABASE IF EXISTS db3;');
lines.push('DROP DATABASE IF EXISTS db4;');
lines.push('CREATE DATABASE db1;');
lines.push('CREATE DATABASE db2;');
lines.push('CREATE DATABASE db3;');
lines.push('CREATE DATABASE db4;');

// db1.t1: daily range columns, retention 180
{
  const parts = [];
  for (let d = '2026-05-01'; d < '2027-01-01'; d = addDays(d, 1)) {
    parts.push(`  PARTITION ${dayName(d)} VALUES LESS THAN ('${addDays(d, 1)}')`);
  }
  parts.push('  PARTITION pmax VALUES LESS THAN (MAXVALUE)');
  lines.push(`CREATE TABLE db1.t1 (
  id BIGINT NOT NULL AUTO_INCREMENT,
  created_at DATETIME NOT NULL,
  payload VARCHAR(64),
  PRIMARY KEY (id, created_at),
  KEY idx_created (created_at)
) PARTITION BY RANGE COLUMNS(created_at) (
${parts.join(',\n')}
);`);
}

// db2.t2: weekly range columns, retention 30
{
  const parts = [];
  for (let d = '2026-09-07'; d <= '2026-12-28'; d = addDays(d, 7)) {
    parts.push(`  PARTITION pW${d.replace(/-/g, '')} VALUES LESS THAN ('${addDays(d, 7)}')`);
  }
  parts.push('  PARTITION pmax VALUES LESS THAN (MAXVALUE)');
  lines.push(`CREATE TABLE db2.t2 (
  id BIGINT NOT NULL AUTO_INCREMENT,
  created_at DATETIME NOT NULL,
  payload VARCHAR(64),
  PRIMARY KEY (id, created_at),
  KEY idx_created (created_at)
) PARTITION BY RANGE COLUMNS(created_at) (
${parts.join(',\n')}
);`);
}

// db3.t3: monthly range columns, retention 180
{
  const parts = [];
  let y = 2025, m = 7;
  while (y < 2027 || (y === 2027 && m < 1)) {
    const cur = `${y}-${String(m).padStart(2, '0')}-01`;
    let ny = y, nm = m + 1;
    if (nm > 12) { nm = 1; ny++; }
    const next = `${ny}-${String(nm).padStart(2, '0')}-01`;
    parts.push(`  PARTITION pM${y}${String(m).padStart(2, '0')} VALUES LESS THAN ('${next}')`);
    y = ny; m = nm;
  }
  parts.push('  PARTITION pmax VALUES LESS THAN (MAXVALUE)');
  lines.push(`CREATE TABLE db3.t3 (
  id BIGINT NOT NULL AUTO_INCREMENT,
  created_at DATETIME NOT NULL,
  payload VARCHAR(64),
  PRIMARY KEY (id, created_at),
  KEY idx_created (created_at)
) PARTITION BY RANGE COLUMNS(created_at) (
${parts.join(',\n')}
);`);
}

// db4.t4: monthly range on integer epoch seconds, retention 180
{
  const parts = [];
  let y = 2025, m = 7;
  while (y < 2027 || (y === 2027 && m < 1)) {
    const cur = `${y}-${String(m).padStart(2, '0')}-01`;
    let ny = y, nm = m + 1;
    if (nm > 12) { nm = 1; ny++; }
    const next = `${ny}-${String(nm).padStart(2, '0')}-01`;
    parts.push(`  PARTITION pT${y}${String(m).padStart(2, '0')} VALUES LESS THAN (${epochShanghai(next)})`);
    y = ny; m = nm;
  }
  parts.push('  PARTITION pmax VALUES LESS THAN (MAXVALUE)');
  lines.push(`CREATE TABLE db4.t4 (
  id BIGINT NOT NULL AUTO_INCREMENT,
  ts BIGINT NOT NULL,
  payload VARCHAR(64),
  PRIMARY KEY (id, ts),
  KEY idx_ts (ts)
) PARTITION BY RANGE (ts) (
${parts.join(',\n')}
);`);
}

// sample rows
lines.push(`INSERT INTO db1.t1 (created_at, payload) VALUES
 ('2026-05-10 10:00:00','row-a'),('2026-06-10 10:00:00','row-b'),
 ('2026-06-19 10:00:00','row-c'),('2026-06-20 10:00:00','row-d'),
 ('2026-07-15 10:00:00','row-e'),('2026-12-17 09:00:00','row-now');

INSERT INTO db2.t2 (created_at, payload) VALUES
 ('2026-09-10 10:00:00','w1'),('2026-10-20 10:00:00','w2'),
 ('2026-11-09 10:00:00','w3'),('2026-11-16 10:00:00','w4'),
 ('2026-11-17 10:00:00','w5'),('2026-12-17 09:00:00','w-now');

INSERT INTO db3.t3 (created_at, payload) VALUES
 ('2025-08-15 10:00:00','m1'),('2026-05-15 10:00:00','m2'),
 ('2026-06-01 00:00:00','m3'),('2026-06-21 10:00:00','m4'),
 ('2026-12-17 09:00:00','m-now');

INSERT INTO db4.t4 (ts, payload) VALUES
 (${epochShanghai('2025-08-15')}, 't1'),(${epochShanghai('2026-05-15')}, 't2'),
 (${epochShanghai('2026-06-01')}, 't3'),(${epochShanghai('2026-12-17')}, 't-now');

ANALYZE TABLE db1.t1;
ANALYZE TABLE db2.t2;
ANALYZE TABLE db3.t3;
ANALYZE TABLE db4.t4;
`);

const out = path.join(__dirname, 'demo_seed.sql');
fs.writeFileSync(out, lines.join('\n'));
console.log('written', out);
