package planner

import (
	"testing"
	"time"

	"partition-platform/internal/model"
	"partition-platform/internal/tidbmeta"
)

func loc(t *testing.T) *time.Location {
	l, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestPlanTableDaily(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, l)
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE COLUMNS", Expression: "`created_at`",
		Columns: map[string]tidbmeta.ColumnMeta{"created_at": {Name: "created_at", DataType: "datetime"}},
		Partitions: []tidbmeta.PartitionMeta{
			{Name: "p1", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "'2026-06-19 00:00:00'", Ordinal: 1, Rows: 1},
			{Name: "p2", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "'2026-06-20 00:00:00'", Ordinal: 2, Rows: 2},
			{Name: "p3", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "'2026-06-21 00:00:00'", Ordinal: 3, Rows: 3},
			{Name: "pmax", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "MAXVALUE", Ordinal: 4, Rows: 9},
		},
	}
	cfg := model.Config{TableSchema: "db1", TableName: "t1", RetentionDays: 180, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	// cutoff = 2026-06-20 10:00; upper <= cutoff: p1 (06-19) and p2 (06-20 00:00) are expired, p3 (06-21) kept.
	if it.Status != "pending" {
		t.Fatalf("expected pending, got %s (%s)", it.Status, it.Note)
	}
	if it.PartitionCount != 2 || it.Partitions[0].Name != "p1" || it.Partitions[1].Name != "p2" {
		t.Fatalf("unexpected partitions: %+v", it.Partitions)
	}
	want := "ALTER TABLE `db1`.`t1` DROP PARTITION `p1`, `p2`;"
	if it.SQLText != want {
		t.Fatalf("sql mismatch: %s", it.SQLText)
	}
}

func TestPlanTableWeekly(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	mk := func(desc string, ord int) tidbmeta.PartitionMeta {
		return tidbmeta.PartitionMeta{Name: "p" + desc, Method: "RANGE COLUMNS", Expression: "`created_at`", Description: desc, Ordinal: ord}
	}
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE COLUMNS", Expression: "`created_at`",
		Columns: map[string]tidbmeta.ColumnMeta{"created_at": {Name: "created_at", DataType: "datetime"}},
		Partitions: []tidbmeta.PartitionMeta{
			mk("'2026-11-16 00:00:00'", 1),
			mk("'2026-11-23 00:00:00'", 2),
			mk("'2026-11-30 00:00:00'", 3),
			mk("'2026-12-07 00:00:00'", 4),
			mk("'2026-12-14 00:00:00'", 5),
			mk("MAXVALUE", 6),
		},
	}
	cfg := model.Config{TableSchema: "db2", TableName: "t2", RetentionDays: 30, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	// cutoff = 2026-11-17 14:00 -> only upper 11-16 is expired
	if it.Status != "pending" || it.PartitionCount != 1 || it.Partitions[0].Upper != "2026-11-16 00:00:00" {
		t.Fatalf("unexpected result: %+v", it)
	}
}

func TestPlanTableMonthly(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	mk := func(name, desc string, ord int) tidbmeta.PartitionMeta {
		return tidbmeta.PartitionMeta{Name: name, Method: "RANGE COLUMNS", Expression: "`created_at`", Description: desc, Ordinal: ord}
	}
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE COLUMNS", Expression: "`created_at`",
		Columns: map[string]tidbmeta.ColumnMeta{"created_at": {Name: "created_at", DataType: "datetime"}},
		Partitions: []tidbmeta.PartitionMeta{
			mk("p202604", "'2026-05-01 00:00:00'", 1),
			mk("p202605", "'2026-06-01 00:00:00'", 2),
			mk("p202606", "'2026-07-01 00:00:00'", 3),
			mk("pmax", "MAXVALUE", 4),
		},
	}
	cfg := model.Config{TableSchema: "db3", TableName: "t3", RetentionDays: 180, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	if it.Status != "pending" || it.PartitionCount != 2 {
		t.Fatalf("unexpected: %+v", it)
	}
}

func TestPlanTableEpoch(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	epoch := func(s string) string {
		tm, _ := time.ParseInLocation("2006-01-02", s, l)
		return timeFigure(tm.Unix())
	}
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE", Expression: "`ts`",
		Columns: map[string]tidbmeta.ColumnMeta{"ts": {Name: "ts", DataType: "bigint"}},
		Partitions: []tidbmeta.PartitionMeta{
			{Name: "pT1", Method: "RANGE", Expression: "`ts`", Description: epoch("2026-06-01"), Ordinal: 1},
			{Name: "pT2", Method: "RANGE", Expression: "`ts`", Description: epoch("2026-07-01"), Ordinal: 2},
			{Name: "pmax", Method: "RANGE", Expression: "`ts`", Description: "MAXVALUE", Ordinal: 3},
		},
	}
	cfg := model.Config{TableSchema: "db4", TableName: "t4", RetentionDays: 180, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	if it.Status != "pending" || it.PartitionCount != 1 || it.Partitions[0].Name != "pT1" {
		t.Fatalf("unexpected: %+v", it)
	}
}

func timeFigure(n int64) string {
	return itoa(n)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestPlanTableMaxValueAndGuards(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	mk := func(desc string, ord int) tidbmeta.PartitionMeta {
		return tidbmeta.PartitionMeta{Name: "p" + desc, Method: "RANGE COLUMNS", Expression: "`created_at`", Description: desc, Ordinal: ord}
	}
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE COLUMNS", Expression: "`created_at`",
		Columns: map[string]tidbmeta.ColumnMeta{"created_at": {Name: "created_at", DataType: "datetime"}},
		Partitions: []tidbmeta.PartitionMeta{
			mk("'2020-01-01 00:00:00'", 1),
			mk("'2020-01-02 00:00:00'", 2),
			mk("MAXVALUE", 3),
		},
	}
	cfg := model.Config{TableSchema: "d", TableName: "t", RetentionDays: 30, TimeKind: "auto", MaxDropPerRun: 1}
	it := PlanTable(cfg, meta, now, l)
	if it.Status != "pending" || it.PartitionCount != 1 || it.Partitions[0].Name != "p'2020-01-01 00:00:00'" {
		t.Fatalf("max_drop_per_run guard failed: %+v", it)
	}
	if it.Partitions[0].Name == "MAXVALUE" {
		t.Fatal("MAXVALUE must never be dropped")
	}
}

func TestPlanTableSkipUnsupported(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	meta := &tidbmeta.TableMeta{Exists: true, Partitioned: true, Method: "HASH"}
	cfg := model.Config{TableSchema: "d", TableName: "t", RetentionDays: 30, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	if it.Status != "skipped" {
		t.Fatalf("expected skipped for HASH partition, got %s", it.Status)
	}
}

func TestPlanTableNoop(t *testing.T) {
	l := loc(t)
	now := time.Date(2026, 12, 17, 14, 0, 0, 0, l)
	meta := &tidbmeta.TableMeta{
		Exists: true, Partitioned: true, Method: "RANGE COLUMNS", Expression: "`created_at`",
		Columns: map[string]tidbmeta.ColumnMeta{"created_at": {Name: "created_at", DataType: "datetime"}},
		Partitions: []tidbmeta.PartitionMeta{
			{Name: "p1", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "'2026-12-01 00:00:00'", Ordinal: 1},
			{Name: "pmax", Method: "RANGE COLUMNS", Expression: "`created_at`", Description: "MAXVALUE", Ordinal: 2},
		},
	}
	cfg := model.Config{TableSchema: "d", TableName: "t", RetentionDays: 180, TimeKind: "auto", MaxDropPerRun: 100}
	it := PlanTable(cfg, meta, now, l)
	if it.Status != "noop" {
		t.Fatalf("expected noop, got %s", it.Status)
	}
}

func TestSnapshotHashStable(t *testing.T) {
	items := []model.Item{
		{TableSchema: "a", TableName: "t1", Status: "pending", Partitions: []model.PartitionBound{{Name: "p1"}, {Name: "p2"}}},
		{TableSchema: "a", TableName: "t2", Status: "pending", Partitions: []model.PartitionBound{{Name: "p3"}}},
	}
	h1 := SnapshotHash(items)
	h2 := SnapshotHash([]model.Item{items[1], items[0]})
	if h1 != h2 {
		t.Fatal("hash should be order independent")
	}
	items[1].Partitions[0].Name = "p4"
	if SnapshotHash(items) == h1 {
		t.Fatal("hash should change when partitions change")
	}
}
