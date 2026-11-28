package domain

import (
    "errors"
    "regexp"
)

type EstadoTransaccion string

const (
    EstadoPendiente  EstadoTransaccion = "PENDIENTE"
    EstadoAprobada   EstadoTransaccion = "APROBADA"
    EstadoRechazada  EstadoTransaccion = "RECHAZADA"
)

var (
    ErrMSISDNInvalido = errors.New("violacion ITU-T E.164: numero telefonico invalido")
    ErrMontoInvalido  = errors.New("invariante de dominio: monto_centavos debe ser mayor a cero")
    ErrIDVacio        = errors.New("invariante de dominio: id de transaccion obligatorio")
    ErrIdempVacia     = errors.New("invariante de dominio: idempotency_key obligatoria")
    ErrEstadoInvalido = errors.New("transicion de estado no permitida")
)

var regexE164 = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

type TransaccionRecarga struct {
    ID            string
    IdempKey      string
    MSISDN        string
    MontoCentavos int64
    Estado        EstadoTransaccion
}

func NuevaTransaccionRecarga(id, idempKey, msisdn string, montoCentavos int64) (*TransaccionRecarga, error) {
    if id == "" {
        return nil, ErrIDVacio
    }
    if idempKey == "" {
        return nil, ErrIdempVacia
    }
    if !regexE164.MatchString(msisdn) {
        return nil, ErrMSISDNInvalido
    }
    if montoCentavos <= 0 {
        return nil, ErrMontoInvalido
    }

    return &TransaccionRecarga{
        ID:            id,
        IdempKey:      idempKey,
        MSISDN:        msisdn,
        MontoCentavos: montoCentavos,
        Estado:        EstadoPendiente,
    }, nil
}

func (t *TransaccionRecarga) Aprobar() error {
    if t.Estado != EstadoPendiente {
        return ErrEstadoInvalido
    }
    t.Estado = EstadoAprobada
    return nil
}

func (t *TransaccionRecarga) Rechazar() error {
    if t.Estado != EstadoPendiente {
        return ErrEstadoInvalido
    }
    t.Estado = EstadoRechazada
    return nil
}
