package core_postgres_pool

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool определяет интерфейс взаимодействия с пулом соединений PostgreSQL.
// Использование интерфейса позволяет изолировать репозитории и подменять БД моками в тестах.
type Pool interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Close()
	OpTimeout() time.Duration
}

// ConnectionPool реализует интерфейс Pool поверх *pgxpool.Pool с хранением таймаута операций.
type ConnectionPool struct {
	*pgxpool.Pool
	opTimeout time.Duration
}

// NewConnectionPool создаёт новый пул соединений с PostgreSQL и проверяет доступность БД вызовом Ping.
func NewConnectionPool(
	ctx context.Context,
	config Config,
) (*ConnectionPool, error) {
	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)
	pgxconfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf("parse pgxconfig: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, pgxconfig)
	if err != nil {
		return nil, fmt.Errorf("create pgxpool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("pgxpool ping: %w", err)
	}
	return &ConnectionPool{
		Pool:      pool,
		opTimeout: config.Timeout,
	}, nil
}

// OpTimeout возвращает максимальное допустимое время выполнения одного запроса к БД.
func (p *ConnectionPool) OpTimeout() time.Duration {
	return p.opTimeout
}
