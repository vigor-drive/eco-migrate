//go:build clickhouse

package cli

import (
	_ "github.com/ClickHouse/clickhouse-go"
	_ "github.com/vigor-drive/eco-migrate/database/clickhouse"
)
