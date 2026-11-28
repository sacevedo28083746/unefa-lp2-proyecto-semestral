# Análisis de Fallos: Corrupción del Registro `RIP` por Desbordamiento de Pila

## 1. Diagrama de Ishikawa (Causa-Efecto en Sistemas)

```mermaid
flowchart LR
    subgraph Causas["Causas Contribuyentes"]
        C1["Código y Memoria: funciones sin límite de tamaño y validación ausente de longitud de entrada"]
        C2["Compilación y Build: ausencia de Stack Canaries, flags desactivados o código legado"]
        C3["Arquitectura y Entorno: pila ejecutable (NX/DEP desactivado) o ASLR inactivo/predecible"]
        C4["Pruebas y Operación: falta de pruebas de límites, fuzzing o análisis estático previo"]
    end
    Efecto["Corrupción del registro RIP por desbordamiento de pila"]

    C1 --> Efecto
    C2 --> Efecto
    C3 --> Efecto
    C4 --> Efecto
```

## 2. Árbol de Fallos (FTA — Compuertas `AND` y `OR`)

```mermaid
flowchart TD
    TOP["Evento Tope: Corrupción del registro RIP por desbordamiento de pila"]
    AND1["Compuerta AND: Desbordamiento efectivo sobre la dirección de retorno"]
    OR1["Compuerta OR: Entrada no acotada hacia buffer en Stack"]
    E1["Escritura excede capacidad del arreglo local"]
    E2["Falta de control de longitud en origen externo"]
    OR2["Compuerta OR: Barreras de mitigación no impiden alterar RIP"]
    E3["Stack Canary ausente o no verificado antes de RET"]
    E4["Protección de memoria / ASLR insuficiente para el flujo"]

    TOP --> AND1
    AND1 --> OR1
    AND1 --> OR2
    OR1 --> E1
    OR1 --> E2
    OR2 --> E3
    OR2 --> E4
```

### ¿Por qué se utiliza una compuerta `AND` en el evento principal?
Escribir más bytes de los que caben en un búfer del *Stack* no siempre provoca una corrupción efectiva del registro `RIP`: si existe un *Stack Canary* válido y se detecta la alteración antes de ejecutar `ret`, el programa aborta de inmediato. La compuerta `AND` refleja que deben coincidir tanto la escritura fuera de límites sobre la pila como la ausencia o superación de las barreras que impiden desviar el flujo.

## 3. Contramedidas Técnicas
* Compilar con `-fstack-protector-strong`, `-D_FORTIFY_SOURCE=2` y `-Wall -Wextra -Werror`.
* Validar siempre la longitud de las entradas y usar funciones con límite explícito de tamaño en lugar de copias sin cota.
* Mantener activas las mitigaciones del sistema y compilador (`NX`/`DEP` y `ASLR`).