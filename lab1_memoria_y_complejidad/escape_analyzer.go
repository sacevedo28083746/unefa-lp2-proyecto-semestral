package main

import (
	"fmt"
	"time"
)

// Sesion5G representa un registro de sesion de red movil.
type Sesion5G struct {
	IMSI       uint64
	CeldaID    uint32
	LatenciaMs float64
	Activa     bool
}

// CrearEnStackPorValor retorna la estructura por valor; mientras no escape,
// permanece en el marco de pila (Stack) de la goroutine.
func CrearEnStackPorValor(imsi uint64, celda uint32) Sesion5G {
	s := Sesion5G{
		IMSI:       imsi,
		CeldaID:    celda,
		LatenciaMs: 12.4,
		Activa:     true,
	}
	return s
}

// CrearConEscapeAlHeap retorna un puntero a una variable local (&s),
// lo que fuerza al compilador de Go a asignar s en el Heap.
func CrearConEscapeAlHeap(imsi uint64, celda uint32) *Sesion5G {
	s := Sesion5G{
		IMSI:       imsi,
		CeldaID:    celda,
		LatenciaMs: 18.9,
		Activa:     true,
	}
	return &s
}

func buscarLineal(lista []Sesion5G, objetivo uint64) bool {
	for i := range lista {
		if lista[i].IMSI == objetivo {
			return true
		}
	}
	return false
}

func main() {
	const totalAbonados = 100_000
	const consultas = 1_000

	// Demostracion de asignacion en Stack vs. escape al Heap
	sesionStack := CrearEnStackPorValor(734010000000001, 101)
	sesionHeap := CrearConEscapeAlHeap(734010000000002, 102)
	fmt.Printf("Muestra Stack -> IMSI: %d, Celda: %d\n", sesionStack.IMSI, sesionStack.CeldaID)
	fmt.Printf("Muestra Heap  -> IMSI: %d, Celda: %d\n\n", sesionHeap.IMSI, sesionHeap.CeldaID)

	// Preparacion de N = 100,000 abonados
	abonadosSlice := make([]Sesion5G, totalAbonados)
	abonadosMap := make(map[uint64]Sesion5G, totalAbonados)

	for i := 0; i < totalAbonados; i++ {
		imsi := uint64(734010000000000 + i)
		reg := Sesion5G{
			IMSI:       imsi,
			CeldaID:    uint32(i % 512),
			LatenciaMs: float64(10 + (i % 40)),
			Activa:     true,
		}
		abonadosSlice[i] = reg
		abonadosMap[imsi] = reg
	}

	// 1,000 busquedas con complejidad O(n) en slice
	var encontradosSlice int
	inicioSlice := time.Now()
	for q := 0; q < consultas; q++ {
		objetivo := uint64(734010000000000 + ((q * 97) % totalAbonados))
		if buscarLineal(abonadosSlice, objetivo) {
			encontradosSlice++
		}
	}
	duracionSliceUs := float64(time.Since(inicioSlice).Microseconds())

	// 1,000 busquedas con complejidad O(1) promedio en map
	var encontradosMap int
	inicioMap := time.Now()
	for q := 0; q < consultas; q++ {
		objetivo := uint64(734010000000000 + ((q * 97) % totalAbonados))
		if _, ok := abonadosMap[objetivo]; ok {
			encontradosMap++
		}
	}
	duracionMapUs := float64(time.Since(inicioMap).Microseconds())

	fmt.Printf("Benchmark (%d consultas sobre N=%d abonados):\n", consultas, totalAbonados)
	fmt.Printf("  Busqueda lineal O(n) en slice : %.2f us (encontrados: %d)\n", duracionSliceUs, encontradosSlice)
	fmt.Printf("  Busqueda directa O(1) en map  : %.2f us (encontrados: %d)\n", duracionMapUs, encontradosMap)
}