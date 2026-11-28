import asyncio
import re
from dataclasses import dataclass

E164_PATTERN = re.compile(r"^\+[1-9]\d{6,14}$")


@dataclass(slots=True)
class TransaccionAsync:
    tx_id: str
    msisdn: str
    monto_centavos: int


@dataclass(slots=True)
class ResultadoValidacion:
    tx_id: str
    valida: bool
    motivo: str


async def validar_transaccion(tx: TransaccionAsync) -> ResultadoValidacion:
    await asyncio.sleep(0.02)
    if not E164_PATTERN.match(tx.msisdn):
        return ResultadoValidacion(tx.tx_id, False, "Formato MSISDN E.164 invalido")
    if tx.monto_centavos < 100:
        return ResultadoValidacion(tx.tx_id, False, "Monto menor al minimo (100 centavos)")
    return ResultadoValidacion(tx.tx_id, True, "Transaccion valida")


async def validar_lote(lote: list[TransaccionAsync]) -> list[ResultadoValidacion]:
    tareas = [validar_transaccion(tx) for tx in lote]
    return await asyncio.gather(*tareas)


async def main() -> None:
    lote: list[TransaccionAsync] = [
        TransaccionAsync("PY-01", "+584121234567", 5000),
        TransaccionAsync("PY-02", "04141234567", 3000),
        TransaccionAsync("PY-03", "+584169876543", 50),
        TransaccionAsync("PY-04", "+584245550199", 250000),
    ]

    resultados = await validar_lote(lote)
    for res in resultados:
        print(f"[{res.tx_id}] Valida={res.valida} -> {res.motivo}")

    print(
        "Nota GIL: asyncio coordina corrutinas en un solo hilo para I/O concurrente; "
        "para calculo CPU-intensivo puro el GIL serializa bytecode en un hilo o requiere multiprocessing."
    )


if __name__ == "__main__":
    asyncio.run(main())