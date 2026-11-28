<script lang="ts">
  interface CellTelemetryDTO {
    cellId: string;
    latencyMs: number;
    packetLossPct: number;
    throughputMbps: number;
  }

  let packets = $state<CellTelemetryDTO[]>([
    { cellId: "CELL-GUA-01", latencyMs: 18.4, packetLossPct: 0.2, throughputMbps: 420.0 },
    { cellId: "CELL-GUA-02", latencyMs: 64.2, packetLossPct: 1.8, throughputMbps: 195.5 },
    { cellId: "CELL-VAL-03", latencyMs: 24.1, packetLossPct: 0.4, throughputMbps: 380.0 },
    { cellId: "CELL-VAL-04", latencyMs: 78.9, packetLossPct: 2.6, throughputMbps: 150.2 }
  ]);

  let lastBurstMs = $state<number>(0);

  let metrics = $derived.by(() => {
    if (packets.length === 0) {
      return { avgLatencyMs: 0, criticalCellsCount: 0, maxLatencyMs: 0 };
    }
    let sumLatency = 0;
    let criticalCount = 0;
    let maxLatency = 0;

    for (const pkt of packets) {
      sumLatency += pkt.latencyMs;
      if (pkt.latencyMs > 50) {
        criticalCount += 1;
      }
      if (pkt.latencyMs > maxLatency) {
        maxLatency = pkt.latencyMs;
      }
    }

    return {
      avgLatencyMs: Number((sumLatency / packets.length).toFixed(2)),
      criticalCellsCount: criticalCount,
      maxLatencyMs: Number(maxLatency.toFixed(2))
    };
  });

  function handleInjectBurst() {
    const start = performance.now();

    const burst: CellTelemetryDTO[] = Array.from({ length: 20 }, (_, idx) => {
      const n = idx + 1;
      const latencyMs = Number((12 + ((n * 19) % 85) + Math.random() * 10).toFixed(2));
      return {
        cellId: `CELL-5G-${String(n).padStart(2, "0")}`,
        latencyMs,
        packetLossPct: Number(((n % 6) * 0.55).toFixed(2)),
        throughputMbps: Number((140 + ((n * 37) % 520)).toFixed(1))
      };
    });

    packets = [...burst, ...packets].slice(0, 50);

    requestAnimationFrame(() => {
      lastBurstMs = Number((performance.now() - start).toFixed(3));
    });
  }
</script>

<section>
  <h2>Panel de Telemetría 5G — Svelte 5 (Runes AOT sin VDOM)</h2>
  <button type="button" onclick={handleInjectBurst}>
    Inyectar ráfaga de 20 paquetes
  </button>

  <p>
    Tiempo medición ráfaga (performance.now): <strong>{lastBurstMs} ms</strong> | Latencia
    promedio: <strong>{metrics.avgLatencyMs} ms</strong> | Celdas críticas (&gt;50 ms):
    <strong>{metrics.criticalCellsCount}</strong> | Pico: <strong>{metrics.maxLatencyMs} ms</strong>
  </p>

  <div style="display: grid; gap: 8px;">
    {#each packets as pkt (`${pkt.cellId}-${pkt.latencyMs}-${pkt.throughputMbps}`)}
      {@const ratio = Math.min(1, pkt.latencyMs / 100)}
      {@const isCritical = pkt.latencyMs > 50}
      <div
        style="border: 1px solid #cbd5e1; border-radius: 6px; padding: 8px; opacity: {isCritical ? 1 : 0.92};"
      >
        <div>
          <strong>{pkt.cellId}</strong> — Latencia: {pkt.latencyMs} ms | Pérdida:
          {pkt.packetLossPct}% | Rendimiento: {pkt.throughputMbps} Mbps
        </div>
        <div
          style="margin-top: 6px; height: 6px; background-color: #e2e8f0; overflow: hidden;"
        >
          <div
            style="height: 100%; width: 100%; transform-origin: left center; transform: scaleX({ratio}); background-color: {isCritical ? '#dc2626' : '#16a34a'}; transition: transform 180ms ease-out;"
          ></div>
        </div>
      </div>
    {/each}
  </div>
</section>
