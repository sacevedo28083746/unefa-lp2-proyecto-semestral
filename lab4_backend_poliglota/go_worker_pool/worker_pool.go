package main

import (
    "fmt"
    "sync"
    "sync/atomic"
)

type Transaccion struct {
    ID           string
    MSISDN       string
    MontoCentavo int64
}

type ResultadoAuditoria struct {
    IDTransaccion string
    Aprobada      bool
    Detalle       string
}

type ProcesadorTransaccion interface {
    Procesar(tx Transaccion) ResultadoAuditoria
}

type ValidadorReglas struct {
    LimiteCentavos int64
}

func (v ValidadorReglas) Procesar(tx Transaccion) ResultadoAuditoria {
    if tx.MontoCentavo <= 0 {
        return ResultadoAuditoria{
            IDTransaccion: tx.ID,
            Aprobada:      false,
            Detalle:       "Monto invalido",
        }
    }
    if tx.MontoCentavo > v.LimiteCentavos {
        return ResultadoAuditoria{
            IDTransaccion: tx.ID,
            Aprobada:      false,
            Detalle:       "Excede limite operativo",
        }
    }
    return ResultadoAuditoria{
        IDTransaccion: tx.ID,
        Aprobada:      true,
        Detalle:       "Aprobada sin incidencias",
    }
}

func EjecutarWorkerPool(
    numWorkers int,
    procesador ProcesadorTransaccion,
    jobs <-chan Transaccion,
    results chan<- ResultadoAuditoria,
    aprobadas *atomic.Int64,
    rechazadas *atomic.Int64,
) {
    var wg sync.WaitGroup
    for w := 0; w < numWorkers; w++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for tx := range jobs {
                res := procesador.Procesar(tx)
                if res.Aprobada {
                    aprobadas.Add(1)
                } else {
                    rechazadas.Add(1)
                }
                results <- res
            }
        }()
    }

    go func() {
        wg.Wait()
        close(results)
    }()
}

func main() {
    transacciones := []Transaccion{
        {ID: "TRX-01", MSISDN: "+584121112233", MontoCentavo: 5000},
        {ID: "TRX-02", MSISDN: "+584142223344", MontoCentavo: 1500000},
        {ID: "TRX-03", MSISDN: "+584163334455", MontoCentavo: 12000},
        {ID: "TRX-04", MSISDN: "+584244445566", MontoCentavo: -100},
        {ID: "TRX-05", MSISDN: "+584265556677", MontoCentavo: 8500},
        {ID: "TRX-06", MSISDN: "+584126667788", MontoCentavo: 990000},
    }

    jobs := make(chan Transaccion, len(transacciones))
    results := make(chan ResultadoAuditoria, len(transacciones))

    var aprobadas atomic.Int64
    var rechazadas atomic.Int64

    procesador := ValidadorReglas{LimiteCentavos: 500_000}
    EjecutarWorkerPool(4, procesador, jobs, results, &aprobadas, &rechazadas)

    for _, tx := range transacciones {
        jobs <- tx
    }
    close(jobs)

    for res := range results {
        fmt.Printf("[%s] Aprobada=%t | %s\n", res.IDTransaccion, res.Aprobada, res.Detalle)
    }

    fmt.Printf("Totales -> Aprobadas: %d, Rechazadas: %d\n", aprobadas.Load(), rechazadas.Load())
}
