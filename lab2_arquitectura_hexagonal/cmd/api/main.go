package main

import (
    "fmt"
    "lab2_arquitectura_hexagonal/internal/adapters"
    "lab2_arquitectura_hexagonal/internal/application"
)

func main() {
    repo := adapters.NuevoRepositorioMemoria()
    pasarela := adapters.NuevaPasarelaSimulada()
    auditoria := &adapters.AuditoriaConsola{}
    servicio := application.NuevoServicioRecarga(repo, pasarela, auditoria)

    fmt.Println("=== (a) RECARGA EXITOSA ===")
    tx1, creada1, err1 := servicio.EjecutarRecarga("TX-001", "11111111-1111-4111-8111-111111111111", "+584144150522", 2500)
    fmt.Printf("Resultado -> CreadaNueva=%v | Err=%v | Tx=%+v\n\n", creada1, err1, tx1)

    fmt.Println("=== (b) RECHAZO POR VIOLACION E.164 ===")
    tx2, creada2, err2 := servicio.EjecutarRecarga("TX-002", "22222222-2222-4222-8222-222222222222", "04144150522", 1500)
    fmt.Printf("Resultado -> CreadaNueva=%v | Err=%v | Tx=%+v\n\n", creada2, err2, tx2)

    fmt.Println("=== (c) TRES REINTENTOS CON LA MISMA IDEMPOTENCY-KEY ===")
    claveRepetida := "33333333-3333-4333-8333-333333333333"
    for intento := 1; intento <= 3; intento++ {
        tx, creada, err := servicio.EjecutarRecarga("TX-003", claveRepetida, "+584129998877", 5000)
        fmt.Printf("Intento %d -> CreadaNueva=%v | Err=%v | Estado=%s | Monto=%d\n", intento, creada, err, tx.Estado, tx.MontoCentavos)
    }

    fmt.Printf("\nTotal real de cobros ejecutados en pasarela para clave repetida (esperado: 1): %d\n", pasarela.TotalCobros()-1)
}
