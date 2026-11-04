import { describe, expect, it } from "vitest";

import {
  curvaVazia,
  dinheiro,
  dinheiroCompacto,
  desenharCurva,
  nomeDoPeriodo,
  textoDoVencimento,
} from "./formatacao";

describe("formatação do painel", () => {
  it("formata centavos e encolhe a partir de mil reais", () => {
    expect(dinheiro(150000)).toBe("R$ 1.500,00");
    expect(dinheiroCompacto(33334)).toBe("R$ 333,34");
    expect(dinheiroCompacto(150000)).toBe("R$ 1,5 mil");
    expect(dinheiroCompacto(1_500_000)).toBe("R$ 15 mil");
  });

  it("nomeia o mês e a semana a partir das datas do servidor", () => {
    expect(nomeDoPeriodo("mensal", "2026-11-01", "2026-11-30")).toBe("Novembro de 2026");
    expect(nomeDoPeriodo("semanal", "2026-11-02", "2026-11-08")).toBe("2 a 8 de nov");
  });

  it("diz quando a parcela vence em relação ao hoje de São Paulo", () => {
    expect(textoDoVencimento("2026-11-03", "2026-11-03")).toBe("vence hoje");
    expect(textoDoVencimento("2026-11-04", "2026-11-03")).toBe("vence amanhã");
    expect(textoDoVencimento("2026-11-06", "2026-11-03")).toBe("vence em 3 dias");
  });

  it("curva vazia não desenha, e o dia depois de hoje fica sem acumulado", () => {
    expect(curvaVazia([{ acumulado: 0, anterior: 0 }])).toBe(true);
    const desenho = desenharCurva(
      [
        { data: "2026-11-03", acumulado: 100, anterior: 40 },
        { data: "2026-11-04", acumulado: null, anterior: 80 },
      ],
      null,
    );
    expect(desenho.yMeta).toBeNull();
    expect(desenho.linha).not.toBeNull();
    expect(desenho.area).toContain("Z");
  });
});
