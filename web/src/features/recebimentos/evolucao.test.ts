import { describe, expect, it } from "vitest";

import type { Recebimento } from "./api/recebimentos";
import { evolucaoPorMes } from "./indicadores";

const base = {
  valorAguardandoCentavos: 100,
  atualizadoEm: "2026-03-10T00:00:00Z",
} as const;

describe("evolucaoPorMes", () => {
  it("soma previsto pela data prevista ou pelo prazo da RPV e recebido pelos pagos", () => {
    const itens = [
      { ...base, status: "aguardando", dataPrevistaPagamento: "2026-02-05" },
      {
        ...base,
        status: "aguardando",
        dataMigracaoRpv: "2026-01-01",
        prazoEsperadoDias: 60,
      },
      {
        ...base,
        status: "pago",
        dataPrevistaPagamento: "2026-02-20",
        pagoEm: "2026-03-10T12:00:00Z",
      },
      { ...base, status: "cancelado", dataPrevistaPagamento: "2026-02-20" },
    ] as Recebimento[];
    expect(evolucaoPorMes(itens)).toEqual([
      { mes: "2026-02", previsto: 200, recebido: 0 },
      { mes: "2026-03", previsto: 100, recebido: 100 },
    ]);
  });
});
