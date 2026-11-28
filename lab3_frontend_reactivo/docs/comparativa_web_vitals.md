# Comparativa Web Vitals y Renderizado Reactivo: React 19 / Next.js 15 vs. Svelte 5

## 1. Presupuesto de cuadro (Frame Budget) y Critical Rendering Path

En el **Critical Rendering Path**, el navegador construye el DOM y el CSSOM, conforma el *Render Tree*, ejecuta *Layout* (cálculo geométrico), *Paint* (rasterizado de píxeles) y *Composite* (composición en capas de GPU). Para mantener fluidez visual sin *jank* ni *layout thrashing* (forzar *Layout* repetitivo dentro del mismo cuadro):

* **Frecuencia a 60 Hz:** `1000 ms / 60 = 16.67 ms` por cuadro.
* **Frecuencia a 120 Hz:** `1000 ms / 120 = 8.33 ms` por cuadro.

Animar propiedades como `transform` (`scaleX`) y `opacity` permite que el trabajo recaiga en la etapa de composición de la GPU en lugar de recalcular el *layout* completo del documento.

## 2. Tabla comparativa técnica

| Criterio | React 19 / Next.js 15 (`useState` + `useMemo` + VDOM) | Svelte 5 (`$state` + `$derived.by` + Runes sin VDOM) |
| :--- | :--- | :--- |
| **Modelo de actualización y complejidad** | Reconciliación de árbol Virtual DOM / Fiber; el *diffing* del árbol escala con el tamaño del subárbol afectado (`O(N)` en el recorrido del árbol comparado). | Reactividad fina basada en señales/runes compiladas (`$state`, `$derived.by`); actualiza directamente los nodos/lectores suscritos (`O(1)` por señal afectada sin diff de VDOM). |
| **Tamaño de bundle JS (orientativo)** | Mayor sobrecarga base por incluir runtime de React y reconciliador VDOM. | Menor sobrecarga de runtime al compilar la reactividad de forma granular en tiempo de compilación. |
| **Hidratación** | Hidrata el árbol de componentes cliente (`"use client"`) para adjuntar controladores y estado reactivo. | Hidratación ligera/granular según la estrategia de compilación y renderizado del framework. |
| **Impacto en INP (*Interaction to Next Paint*)** | Depende de mantener el hilo principal libre y evitar recomputaciones o reconciliaciones pesadas al interactuar. | Reduce trabajo de reconciliación en JS ante cambios puntuales de estado, favoreciendo respuestas rápidas al siguiente cuadro. |
