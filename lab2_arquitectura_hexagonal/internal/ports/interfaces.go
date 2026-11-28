package ports

import "lab2_arquitectura_hexagonal/internal/domain"

type RepositorioTransacciones interface {
    BuscarPorIdempotencia(idempKey string) (*domain.TransaccionRecarga, bool)
    Guardar(tx *domain.TransaccionRecarga) error
}

type PasarelaPagoBancaria interface {
    DebitarCentavos(msisdn string, montoCentavos int64) (string, error)
}

type NotificadorAuditoria interface {
    RegistrarEvento(evento string, detalle string) error
}
