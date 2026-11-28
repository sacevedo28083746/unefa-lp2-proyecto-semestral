import { Worker, isMainThread, parentPort, workerData } from "node:worker_threads";
import { createHash, scryptSync } from "node:crypto";
import { performance } from "node:perf_hooks";

function ejecutarHashingPesado(payload, iteraciones) {
  let digest = createHash("sha256").update(payload).digest("hex");
  for (let i = 0; i < iteraciones; i++) {
    const derived = scryptSync(digest, "unefa-lp2-salt", 32);
    digest = createHash("sha256").update(derived).digest("hex");
  }
  return digest;
}

if (!isMainThread) {
  const { payload, iteraciones } = workerData;
  const inicio = performance.now();
  const hashFinal = ejecutarHashingPesado(payload, iteraciones);
  const duracionMs = (performance.now() - inicio).toFixed(2);
  parentPort.postMessage({ hashFinal, duracionMs });
} else {
  const inicioPrincipal = performance.now();

  const heartbeatInterval = setInterval(() => {
    const elapsed = (performance.now() - inicioPrincipal).toFixed(1);
    console.log(`[Event Loop activo] Heartbeat a los ${elapsed} ms`);
  }, 15);

  const workerPromise = new Promise((resolve, reject) => {
    const worker = new Worker(new URL(import.meta.url), {
      workerData: {
        payload: "LOTE_TRANSACCIONES_5G_2026",
        iteraciones: 80,
      },
    });
    worker.on("message", resolve);
    worker.on("error", reject);
  });

  const resultado = await workerPromise;
  clearInterval(heartbeatInterval);

  console.log(
    `[Worker Thread terminado] Duracion=${resultado.duracionMs} ms | Hash=${resultado.hashFinal.slice(0, 16)}...`
  );
}