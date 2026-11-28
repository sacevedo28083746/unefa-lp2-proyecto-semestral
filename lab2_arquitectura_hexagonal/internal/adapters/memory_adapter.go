package adapters

import (
    "fmt"
    "sync"
    "sync/atomic"
    "lab2_arquitectura_hexagonal/internal/domain"
)

type RepositorioMemoria struct {
    mu           sync.RWMutex
    porIdempKey  map[string]*domain.TransaccionRecarga
}

func NuevoRepositorioMemoria() *RepositorioMemoria {
    return &RepositorioMemoria{
        porIdempKey: make(map[string]*domain.TransaccionRecarga),
    }
}

func (r *RepositorioMemoria) BuscarPorIdempotencia(idempKey string) (*domain.TransaccionRecarga, bool) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    tx, ok := r.porIdempKey[idempKey]
    return tx, ok
}

func (r *RepositorioMemoria) Guardar(tx *domain.TransaccionRecarga) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.porIdempKey[tx.IdempKey] = tx
    return nil
}

type PasarelaSimulada struct {
    cobrosRealizados atomic.Int64
}

func NuevaPasarelaSimulada() *PasarelaSimulada {
    return &PasarelaSimulada{}
}

func (p *PasarelaSimulada) DebitarCentavos(msisdn string, montoCentavos int64) (string, error) {
    n := p.cobrosRealizados.Add(1)
    return fmt.Sprintf("AUTH-%s-%d-%d", msisdn, montoCentavos, n), nil
}

func (p *PasarelaSimulada) TotalCobros() int64 {
    return p.cobrosRealizados.Load()
}

type AuditoriaConsola struct{}

func (a *AuditoriaConsola) RegistrarEvento(evento string, detalle string) error {
    fmt.Printf("  [AUDITORIA] %-26s | %s\n", evento, detalle)
    return nil
}
