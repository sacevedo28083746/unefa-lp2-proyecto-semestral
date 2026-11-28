#include <inttypes.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

/* Estructura con padding por intercalado de campos de distinto tamano */
struct CDR_Desalineado {
    char tipo_red;          /* 1 byte + 7 bytes de padding */
    uint64_t imsi_abonado;  /* 8 bytes */
    char bandera_roaming;   /* 1 byte + 3 bytes de padding */
    uint32_t celda_id;      /* 4 bytes */
    char codigo_estado;     /* 1 byte + 1 byte de padding */
    uint16_t puerto_origen; /* 2 bytes + padding final de alineacion */
};

/* Estructura optimizada ordenando campos de mayor a menor alineacion */
struct CDR_Optimizado {
    uint64_t imsi_abonado;  /* 8 bytes */
    uint32_t celda_id;      /* 4 bytes */
    uint16_t puerto_origen; /* 2 bytes */
    char tipo_red;          /* 1 byte */
    char bandera_roaming;   /* 1 byte */
    char codigo_estado;     /* 1 byte + 1 byte de padding final (total 16 bytes) */
};

/* Segmento de datos inicializados (.data) */
static uint64_t contador_global_cdr = 10000000ULL;

int main(void) {
    /* Variable local en el Stack */
    uint64_t marcador_stack = 42ULL;

    /* Bloque dinamico en el Heap */
    struct CDR_Optimizado *registro_heap = malloc(sizeof(*registro_heap));
    if (registro_heap == NULL) {
        perror("Error al asignar memoria en Heap");
        return EXIT_FAILURE;
    }
    registro_heap->imsi_abonado = 734010000000001ULL;
    registro_heap->celda_id = 5021U;
    registro_heap->puerto_origen = 2152U;
    registro_heap->tipo_red = '5';
    registro_heap->bandera_roaming = 'N';
    registro_heap->codigo_estado = 'A';

    printf("=== SEGMENTOS DE MEMORIA (DIRECCIONES) ===\n");
    printf("Segmento .data (global) : %p\n", (void *)&contador_global_cdr);
    printf("Segmento Stack (local) : %p\n", (void *)&marcador_stack);
    printf("Segmento Heap (malloc) : %p\n\n", (void *)registro_heap);

    printf("=== TAMANO Y OFFSETOF: CDR_Desalineado ===\n");
    printf("sizeof(CDR_Desalineado) = %zu bytes\n", sizeof(struct CDR_Desalineado));
    printf("  offset tipo_red       = %zu\n", offsetof(struct CDR_Desalineado, tipo_red));
    printf("  offset imsi_abonado   = %zu\n", offsetof(struct CDR_Desalineado, imsi_abonado));
    printf("  offset bandera_roaming= %zu\n", offsetof(struct CDR_Desalineado, bandera_roaming));
    printf("  offset celda_id       = %zu\n", offsetof(struct CDR_Desalineado, celda_id));
    printf("  offset codigo_estado  = %zu\n", offsetof(struct CDR_Desalineado, codigo_estado));
    printf("  offset puerto_origen  = %zu\n\n", offsetof(struct CDR_Desalineado, puerto_origen));

    printf("=== TAMANO Y OFFSETOF: CDR_Optimizado ===\n");
    printf("sizeof(CDR_Optimizado)  = %zu bytes\n", sizeof(struct CDR_Optimizado));
    printf("  offset imsi_abonado   = %zu\n", offsetof(struct CDR_Optimizado, imsi_abonado));
    printf("  offset celda_id       = %zu\n", offsetof(struct CDR_Optimizado, celda_id));
    printf("  offset puerto_origen  = %zu\n", offsetof(struct CDR_Optimizado, puerto_origen));
    printf("  offset tipo_red       = %zu\n", offsetof(struct CDR_Optimizado, tipo_red));
    printf("  offset bandera_roaming= %zu\n", offsetof(struct CDR_Optimizado, bandera_roaming));
    printf("  offset codigo_estado  = %zu\n\n", offsetof(struct CDR_Optimizado, codigo_estado));

    /* Calculo de ahorro para 10,000,000 de registros */
    const size_t total_registros = 10000000ULL;
    size_t bytes_desalineado = total_registros * sizeof(struct CDR_Desalineado);
    size_t bytes_optimizado = total_registros * sizeof(struct CDR_Optimizado);
    size_t ahorro_bytes = (bytes_desalineado > bytes_optimizado)
                              ? (bytes_desalineado - bytes_optimizado)
                              : 0;
    double ahorro_millones_bytes = (double)ahorro_bytes / 1000000.0;

    /* Linea de cache L1 de 64 bytes */
    const size_t cache_line_l1 = 64;
    size_t caben_en_l1 = cache_line_l1 / sizeof(struct CDR_Optimizado);

    printf("=== ANALISIS DE CAPACIDAD Y CACHE L1 ===\n");
    printf("Total RAM desalineada (10M) : %zu bytes\n", bytes_desalineado);
    printf("Total RAM optimizada (10M)  : %zu bytes\n", bytes_optimizado);
    printf("Ahorro en 10,000,000 regs   : %.2f millones de bytes (%zu bytes)\n",
           ahorro_millones_bytes, ahorro_bytes);
    printf("CDR_Optimizado en linea L1 (64B): %zu registros por linea\n", caben_en_l1);

    free(registro_heap);
    registro_heap = NULL;

    return EXIT_SUCCESS;
}