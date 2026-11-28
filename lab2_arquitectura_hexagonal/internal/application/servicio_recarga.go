package application

import (
    "fmt"
    "lab2_arquitectura_hexagonal/internal/domain"
    "lab2_arquitectura_hexagonal/internal/ports"
)

type ServicioRecarga struct {
    repo      ports.RepositorioTransacciones
    pasarela  ports.PasarelaPagoBancaria
    auditoria ports.NotificadorAuditoria
}

func NuevoServicioRecarga(
    repo ports.RepositorioTransacciones,
    pasarela ports.PasarelaPagoBancaria,
    auditoria ports.NotificadorAuditoria,
) *ServicioRecarga {
    return &ServicioRecarga{
        repo:      repo,
        pasarela:  pasarela,
        auditoria: auditoria,
    }
}

func (s *ServicioRecarga) EjecutarRecarga(id, idempKey, msisdn string, montoCentavos int64) (*domain.TransaccionRecarga, bool, error) {
    if existente, encontrada := s.repo.BuscarPorIdempotencia(idempKey); encontrada {
        _ = s.auditoria.RegistrarEvento("RECARGA_IDEMPOTENTE", fmt.Sprintf("Key=%s TxID=%s", idempKey, existente.ID))
        return existente, false, nil
    }

    tx, err := domain.NuevaTransaccionRecarga(id, idempKey, msisdn, montoCentavos)
    if err != nil {
        _ = s.auditoria.RegistrarEvento("RECARGA_RECHAZADA_DOMINIO", err.Error())
        return nil, false, err
    }

    if _, err := s.pasarela.DebitarCentavos(tx.MSISDN, tx.MontoCentavos); err != nil {
        _ = tx.Rechazar()
        _ = s.repo.Guardar(tx)
        _ = s.auditoria.RegistrarEvento("RECARGA_FALLIDA_PASARELA", tx.ID)
        return tx, false, err
    }

    _ = tx.Aprobar()
    if err := s.repo.Guardar(tx); err != nil {
        return nil, false, err
    }

    _ = s.auditoria.RegistrarEvento("RECARGA_APROBADA", fmt.Sprintf("TxID=%s Monto=%d", tx.ID, tx.MontoCentavos))
    return tx, true, nil
}
