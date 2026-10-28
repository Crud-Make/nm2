import { describe, expect, it } from "vitest";

import { diferencaPorLinha, linhasDe } from "./diferenca";

describe("diferencaPorLinha", () => {
  it("textos iguais: só linhas iguais", () => {
    expect(diferencaPorLinha(["a", "b"], ["a", "b"])).toEqual([
      { tipo: "igual", texto: "a" },
      { tipo: "igual", texto: "b" },
    ]);
  });

  it("só acrescenta: as novas aparecem no lugar onde entraram", () => {
    expect(diferencaPorLinha(["a", "c"], ["a", "b", "c", "d"])).toEqual([
      { tipo: "igual", texto: "a" },
      { tipo: "acrescentada", texto: "b" },
      { tipo: "igual", texto: "c" },
      { tipo: "acrescentada", texto: "d" },
    ]);
  });

  it("só tira", () => {
    expect(diferencaPorLinha(["a", "b", "c"], ["c"])).toEqual([
      { tipo: "tirada", texto: "a" },
      { tipo: "tirada", texto: "b" },
      { tipo: "igual", texto: "c" },
    ]);
  });

  it("troca no meio: tirada antes da acrescentada, o resto igual", () => {
    expect(diferencaPorLinha(["a", "b", "c"], ["a", "x", "c"])).toEqual([
      { tipo: "igual", texto: "a" },
      { tipo: "tirada", texto: "b" },
      { tipo: "acrescentada", texto: "x" },
      { tipo: "igual", texto: "c" },
    ]);
  });

  it("texto vazio de um lado ou dos dois", () => {
    expect(diferencaPorLinha(linhasDe(""), linhasDe(""))).toEqual([]);
    expect(diferencaPorLinha(linhasDe(""), linhasDe("a\nb"))).toEqual([
      { tipo: "acrescentada", texto: "a" },
      { tipo: "acrescentada", texto: "b" },
    ]);
    expect(diferencaPorLinha(linhasDe("a"), linhasDe(""))).toEqual([
      { tipo: "tirada", texto: "a" },
    ]);
  });

  it("linhasDe separa por quebra de linha e mantém linha em branco do meio", () => {
    expect(linhasDe("a\n\nb")).toEqual(["a", "", "b"]);
  });
});
