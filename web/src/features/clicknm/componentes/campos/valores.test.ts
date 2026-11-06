import { describe, expect, it } from "vitest";

import {
  centavosDe,
  comoData,
  comoIds,
  comoLocal,
  formatarMoeda,
  lerNumeroBr,
  ocultasEm,
  telefoneLimpo,
} from "./valores";

describe("valores dos campos", () => {
  it("lê número no jeito brasileiro", () => {
    expect(lerNumeroBr("1.234,56")).toBe(1234.56);
    expect(lerNumeroBr("-3")).toBe(-3);
    expect(lerNumeroBr("abc")).toBeUndefined();
  });

  it("moeda vira centavos inteiros e volta em R$", () => {
    expect(centavosDe("R$ 1.234,56")).toBe(123456);
    expect(centavosDe("0,1")).toBe(10);
    expect(formatarMoeda(123456, "BRL")).toMatch(/^R\$\s1\.234,56$/);
  });

  it("telefone perde só os separadores", () => {
    expect(telefoneLimpo("+55 (11) 9123-4567")).toBe("+551191234567");
  });

  it("valor fora do formato cai no vazio", () => {
    expect(comoIds(["a", 1, "b"])).toEqual(["a", "b"]);
    expect(comoIds("a")).toEqual([]);
    expect(comoData({ data: "2026-11-10T00:00:00-03:00" })).toEqual({
      data: "2026-11-10T00:00:00-03:00",
      comHora: false,
    });
    expect(comoData("2026-11-10")).toBeUndefined();
    expect(comoLocal({ endereco: "Rua de exemplo, 1", lat: 1 })).toEqual({
      endereco: "Rua de exemplo, 1",
    });
  });
});

describe("relação com tarefa de espaço privado", () => {
  it("conta as ocultas e comoIds fica só com as que a pessoa vê", () => {
    const valor = ["t1", { semAcesso: true }, { semAcesso: true }];
    expect(ocultasEm(valor)).toBe(2);
    expect(comoIds(valor)).toEqual(["t1"]);
    expect(ocultasEm(null)).toBe(0);
  });
});
