import { describe, expect, it } from "vitest";

import { dinheiro, percentual, recebido } from "./formatacao";

describe("dinheiro em centavos", () => {
  it("monta o R$ pelos dígitos, sem dividir o valor", () => {
    expect(dinheiro(0)).toBe("R$ 0,00");
    expect(dinheiro(1)).toBe("R$ 0,01");
    expect(dinheiro(100000)).toBe("R$ 1.000,00");
    expect(dinheiro(33333)).toBe("R$ 333,33");
    expect(dinheiro(33334)).toBe("R$ 333,34");
  });

  it("soma só o que está pago e o percentual é inteiro", () => {
    const parcelas = [
      { situacao: "paga", valorCentavos: 33333 },
      { situacao: "paga", valorCentavos: 33333 },
      { situacao: "aberta", valorCentavos: 33334 },
    ];
    expect(recebido(parcelas)).toBe(66666);
    expect(percentual(66666, 100000)).toBe(66);
    expect(percentual(0, 0)).toBe(0);
  });
});
