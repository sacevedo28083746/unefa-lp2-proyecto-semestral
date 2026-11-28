<?php
declare(strict_types=1);

enum TipoRed: string
{
    case G4 = '4G';
    case G5 = '5G';
    case ROAMING = 'ROAMING';
}

readonly class ReglaTarifaria
{
    public function __construct(
        public TipoRed $tipoRed,
        public int $tarifaBaseCentavos,
        public int $recargoPorMbCentavos,
        public int $volumenMb,
    ) {}

    public function calcularTotalCentavos(): int
    {
        $multiplicador = match ($this->tipoRed) {
            TipoRed::G4 => 1,
            TipoRed::G5 => 2,
            TipoRed::ROAMING => 3,
        };

        return $this->tarifaBaseCentavos + ($this->volumenMb * $this->recargoPorMbCentavos * $multiplicador);
    }
}

$reglas = [
    new ReglaTarifaria(TipoRed::G4, 1500, 10, 200),
    new ReglaTarifaria(TipoRed::G5, 2500, 15, 500),
    new ReglaTarifaria(TipoRed::ROAMING, 5000, 40, 100),
];

foreach ($reglas as $regla) {
    $total = $regla->calcularTotalCentavos();
    echo sprintf(
        "Red=%s | Volumen=%d MB | Total=%d centavos\n",
        $regla->tipoRed->value,
        $regla->volumenMb,
        $total
    );
}