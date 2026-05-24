package postgres

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Cluster holds one primary (read-write) and zero-or-more replicas (read-only).
// Replica() round-robins across replicas; falls back to primary when none are configured.
type Cluster struct {
	primary  *pgxpool.Pool
	replicas []*pgxpool.Pool
	counter  atomic.Uint64
}

func NewCluster(ctx context.Context, primaryDSN string, replicaDSNs []string) (*Cluster, error) {
	primary, err := newPool(ctx, primaryDSN)
	if err != nil {
		return nil, fmt.Errorf("primary: %w", err)
	}
	replicas := make([]*pgxpool.Pool, 0, len(replicaDSNs))
	for _, dsn := range replicaDSNs {
		r, err := newPool(ctx, dsn)
		if err != nil {
			return nil, fmt.Errorf("replica %s: %w", dsn, err)
		}
		replicas = append(replicas, r)
	}
	return &Cluster{primary: primary, replicas: replicas}, nil
}

// Primary returns the read-write pool. Always use this for writes and transactions.
func (c *Cluster) Primary() *pgxpool.Pool { return c.primary }

// Replica returns a read-only pool via round-robin. Falls back to primary if no replicas.
func (c *Cluster) Replica() *pgxpool.Pool {
	if len(c.replicas) == 0 {
		return c.primary
	}
	n := c.counter.Add(1)
	return c.replicas[n%uint64(len(c.replicas))]
}

func (c *Cluster) Close() {
	c.primary.Close()
	for _, r := range c.replicas {
		r.Close()
	}
}
