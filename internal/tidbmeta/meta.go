package tidbmeta

import (
	"context"
	"database/sql"
	"strings"
)

type ColumnMeta struct {
	Name     string
	DataType string
}

type PartitionMeta struct {
	Name        string
	Method      string
	Expression  string
	Description string
	Ordinal     int
	Rows        int64
	PartitionID int64
}

type TableMeta struct {
	Schema      string
	Table       string
	Exists      bool
	Partitioned bool
	Method      string
	Expression  string
	Columns     map[string]ColumnMeta
	Partitions  []PartitionMeta
}

func Load(ctx context.Context, db *sql.DB, schema, table string) (*TableMeta, error) {
	m := &TableMeta{Schema: schema, Table: table, Columns: map[string]ColumnMeta{}}

	var name string
	err := db.QueryRowContext(ctx,
		`SELECT table_name FROM information_schema.tables WHERE table_schema = ? AND table_name = ? AND table_type = 'BASE TABLE'`,
		schema, table).Scan(&name)
	if err == sql.ErrNoRows {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	m.Exists = true

	colRows, err := db.QueryContext(ctx,
		`SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = ? AND table_name = ? ORDER BY ordinal_position`,
		schema, table)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()
	for colRows.Next() {
		var c ColumnMeta
		if err := colRows.Scan(&c.Name, &c.DataType); err != nil {
			return nil, err
		}
		m.Columns[strings.ToLower(c.Name)] = ColumnMeta{Name: c.Name, DataType: strings.ToLower(c.DataType)}
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx,
		`SELECT partition_name, COALESCE(partition_method,''), COALESCE(partition_expression,''), COALESCE(partition_description,''),
		        partition_ordinal_position, COALESCE(table_rows,0), COALESCE(tidb_partition_id,0)
		 FROM information_schema.partitions
		 WHERE table_schema = ? AND table_name = ? AND partition_name IS NOT NULL
		 ORDER BY partition_ordinal_position`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p PartitionMeta
		if err := rows.Scan(&p.Name, &p.Method, &p.Expression, &p.Description, &p.Ordinal, &p.Rows, &p.PartitionID); err != nil {
			return nil, err
		}
		m.Partitions = append(m.Partitions, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(m.Partitions) > 0 {
		m.Partitioned = true
		m.Method = m.Partitions[0].Method
		m.Expression = m.Partitions[0].Expression
	}
	return m, nil
}
