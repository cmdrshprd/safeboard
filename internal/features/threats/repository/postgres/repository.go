// Package threat_postgres_repository реализует слой хранения информации об угрозах в СУБД PostgreSQL.
package threat_postgres_repository

import core_postgres_pool "safeboard/internal/core/repository/postgres/pool"

// ThreatRepository предоставляет методы CRUD-операций над таблицей safeboard.threats.
type ThreatRepository struct {
	pool core_postgres_pool.Pool
}

// NewThreatRepository создаёт новый экземпляр PostgreSQL-репозитория угроз.
func NewThreatRepository(
	pool core_postgres_pool.Pool,
) *ThreatRepository {
	return &ThreatRepository{
		pool: pool,
	}
}
