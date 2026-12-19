import { describe, expect, it } from "vitest";

import { calcularPrazo, rotuloDoPrazo } from "./prazo";

const HOJE = new Date("2026-06-15T15:00:00Z");

describe("prazo calculado no front", () => {
  it("administrativo usa a data prevista; sem data fica sem previsão", () => {
    const futuro = calcularPrazo(
      {
        tipo: "administrativo",
        prazoEsperadoDias: 60,
        dataPrevistaPagamento: "2026-06-20",
      },
      HOJE,
    );
    expect(futuro).toEqual({
      diasRestantes: 5,
      atrasado: false,
      semPrevisao: false,
    });
    expect(rotuloDoPrazo(futuro)).toBe("5d restantes");

    const passado = calcularPrazo(
      {
        tipo: "administrativo",
        prazoEsperadoDias: 60,
        dataPrevistaPagamento: "2026-06-12",
      },
      HOJE,
    );
    expect(passado).toEqual({
      diasRestantes: -3,
      atrasado: true,
      semPrevisao: false,
    });
    expect(rotuloDoPrazo(passado)).toBe("3d atrasado");

    const semData = calcularPrazo(
      { tipo: "administrativo", prazoEsperadoDias: 60 },
      HOJE,
    );
    expect(semData.semPrevisao).toBe(true);
    expect(rotuloDoPrazo(semData)).toBe("sem previsão");
  });

  it("judicial desconta os dias desde a migração do prazo esperado", () => {
    const noPrazo = calcularPrazo(
      {
        tipo: "judicial",
        prazoEsperadoDias: 60,
        dataMigracaoRpv: "2026-06-01",
      },
      HOJE,
    );
    expect(noPrazo).toEqual({
      diasRestantes: 46,
      atrasado: false,
      semPrevisao: false,
    });

    const estourado = calcularPrazo(
      {
        tipo: "judicial",
        prazoEsperadoDias: 60,
        dataMigracaoRpv: "2026-04-01",
      },
      HOJE,
    );
    expect(estourado).toEqual({
      diasRestantes: -15,
      atrasado: true,
      semPrevisao: false,
    });
    expect(rotuloDoPrazo(estourado)).toBe("15d atrasado");

    const semMigracao = calcularPrazo(
      { tipo: "judicial", prazoEsperadoDias: 60 },
      HOJE,
    );
    expect(semMigracao.semPrevisao).toBe(true);
  });
});
