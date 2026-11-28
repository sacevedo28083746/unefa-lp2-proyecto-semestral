use std::sync::{Arc, Mutex};
use std::thread;

#[derive(Debug)]
struct AlertaFraude<'a> {
    id_tx: &'a str,
    msisdn: &'a str,
    motivo: &'a str,
    monto_centavos: u64,
}

#[derive(Debug, Default)]
struct EstadisticasRiesgo {
    total_evaluadas: usize,
    total_alertas: usize,
    monto_riesgo_centavos: u64,
}

fn evaluar_lote<'a>(lote: &[(&'a str, &'a str, u64)], umbral_centavos: u64) -> Vec<AlertaFraude<'a>> {
    let mut alertas = Vec::new();
    for &(id_tx, msisdn, monto_centavos) in lote {
        if monto_centavos >= umbral_centavos {
            alertas.push(AlertaFraude {
                id_tx,
                msisdn,
                motivo: "MONTO_ATIPICO_ALTO",
                monto_centavos,
            });
        } else if msisdn.len() < 11 {
            alertas.push(AlertaFraude {
                id_tx,
                msisdn,
                motivo: "MSISDN_SOSPECHOSO",
                monto_centavos,
            });
        }
    }
    alertas
}

fn main() {
    let registros: Vec<(&str, &str, u64)> = vec![
        ("TX-1001", "+584121234567", 2500),
        ("TX-1002", "+584149999999", 850000),
        ("TX-1003", "+58416", 4500),
        ("TX-1004", "+584245556677", 12000),
        ("TX-1005", "+584267778899", 1250000),
        ("TX-1006", "+584123334455", 1800),
        ("TX-1007", "+584140001122", 950000),
        ("TX-1008", "+58416123", 3200),
    ];

    let stats = Arc::new(Mutex::new(EstadisticasRiesgo::default()));
    let umbral_centavos: u64 = 500_000;
    let num_hilos = 4;
    let chunk_size = (registros.len() + num_hilos - 1) / num_hilos;

    let lotes: Vec<Vec<(&str, &str, u64)>> = registros
        .chunks(chunk_size)
        .map(|c| c.to_vec())
        .collect();

    let mut handles = Vec::new();

    for lote in lotes {
        let stats_clone = Arc::clone(&stats);
        let handle = thread::spawn(move || {
            let alertas = evaluar_lote(&lote, umbral_centavos);
            let mut guard = stats_clone.lock().expect("Error al bloquear mutex");
            guard.total_evaluadas += lote.len();
            guard.total_alertas += alertas.len();
            for alerta in &alertas {
                guard.monto_riesgo_centavos += alerta.monto_centavos;
                println!(
                    "[ALERTA] id={} msisdn={} motivo={} monto_centavos={}",
                    alerta.id_tx, alerta.msisdn, alerta.motivo, alerta.monto_centavos
                );
            }
        });
        handles.push(handle);
    }

    for handle in handles {
        handle.join().expect("Error al unir hilo");
    }

    let final_stats = stats.lock().expect("Error al leer estadisticas finales");
    println!(
        "Resumen Antifraude -> Evaluadas: {}, Alertas: {}, Monto en riesgo (centavos): {}",
        final_stats.total_evaluadas,
        final_stats.total_alertas,
        final_stats.monto_riesgo_centavos
    );
}
