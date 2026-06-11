package templatemethod

import (
	"denethome/internal/domain"
	"sync"
	"time"
)

// ExternalAPIQuerier es la operación abstracta que cada provider implementa.
type ExternalAPIQuerier interface {
	QueryExternalAPI(ip string) (*domain.ThreatIntelRecord, bool, error)
}

type Config struct {
	Name        string
	LocalNet    string
	MemCacheTTL time.Duration
	DbRenewTTL  time.Duration
	Repo        domain.ThreatIntelRepository
	APIKey      string
}

func NewBase(cfg Config, q ExternalAPIQuerier) BaseThreatProcessor {
	return BaseThreatProcessor{
		name:        cfg.Name,
		localNet:    cfg.LocalNet,
		cache:       newMemoryCache(),
		memCacheTTL: cfg.MemCacheTTL,
		dbRenewTTL:  cfg.DbRenewTTL,
		repo:        cfg.Repo,
		apiKey:      cfg.APIKey,
		querier:     q,
		inFlight:    make(map[string]*sync.WaitGroup),
	}
}

func (b *BaseThreatProcessor) SetQuerier(q ExternalAPIQuerier) {
	b.querier = q
}
