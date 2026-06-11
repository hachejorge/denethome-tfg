package threatintel

import (
	"context"
	"errors"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// ErrDailyLimitExceeded se devuelve cuando se ha alcanzado el límite diario de la API.
var ErrDailyLimitExceeded = errors.New("virustotal: límite diario de 500 peticiones alcanzado")

// vtRateLimiter gestiona los dos niveles de límite de la API gratuita de VirusTotal:
//   - 4 peticiones por minuto  → token bucket con burst=1
//   - 500 peticiones por día   → contador con reset a medianoche UTC
type vtRateLimiter struct {
	mu         sync.Mutex
	perMinute  *rate.Limiter // 4 req/min = 1 req cada 15s
	dailyCount int
	dailyMax   int
	resetAt    time.Time // próximo reset del contador diario
}

// newVTRateLimiter construye el rate limiter con los límites de la API gratuita.
func newVTRateLimiter() *vtRateLimiter {
	return &vtRateLimiter{
		// rate.Every(15s) = 4 req/min. Burst=1 para no acumular tokens.
		perMinute: rate.NewLimiter(rate.Every(15*time.Second), 1),
		dailyMax:  500,
		resetAt:   nextMidnightUTC(),
	}
}

// Wait bloquea hasta que se pueda hacer una petición respetando ambos límites,
// o devuelve error si se ha agotado el cupo diario o el contexto se cancela.
func (r *vtRateLimiter) Wait(ctx context.Context) error {
	r.mu.Lock()
	// ¿Hay que resetear el contador diario?
	if time.Now().UTC().After(r.resetAt) {
		r.dailyCount = 0
		r.resetAt = nextMidnightUTC()
	}
	if r.dailyCount >= r.dailyMax {
		r.mu.Unlock()
		return ErrDailyLimitExceeded
	}
	r.dailyCount++
	r.mu.Unlock()

	// Bloquea respetando el límite por minuto.
	return r.perMinute.Wait(ctx)
}

// nextMidnightUTC devuelve el instante de la próxima medianoche en UTC.
func nextMidnightUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
}
