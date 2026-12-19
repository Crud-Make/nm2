import { describe, expect, it } from "vitest";

import { normalizarEtiquetas, porEtiqueta, tirarEtiqueta } from "./etiquetas";

const vinte = Array.from({ length: 20 }, (_, i) => `Etiqueta ${i + 1}`);

describe("regra da etiqueta (spec 012, item 9)", () => {
  it("apara as pontas e descarta vazia ou com mais de 40 caracteres", () => {
    expect(
      normalizarEtiquetas([
        "  Urgente ",
        "",
        "   ",
        "x".repeat(41),
        "y".repeat(40),
      ]),
    ).toEqual(["Urgente", "y".repeat(40)]);
  });

  it("repetida ignorando maiúsculas entra uma vez, com a primeira grafia", () => {
    expect(
      normalizarEtiquetas([
        "Trabalhista",
        "TRABALHISTA",
        "trabalhista ",
        "Família",
      ]),
    ).toEqual(["Trabalhista", "Família"]);
  });

  it("conta caracteres, não bytes", () => {
    expect(normalizarEtiquetas(["ç".repeat(40)])).toEqual(["ç".repeat(40)]);
  });

  it("pôr: repetida não muda a lista; a 21ª e a vazia dão erro", () => {
    expect(porEtiqueta(["Urgente"], " urgente ")).toEqual({
      etiquetas: ["Urgente"],
    });
    expect(porEtiqueta(["Urgente"], "Família")).toEqual({
      etiquetas: ["Urgente", "Família"],
    });
    expect(porEtiqueta(vinte, "Outra")).toHaveProperty("erro");
    expect(porEtiqueta([], "   ")).toHaveProperty("erro");
    expect(porEtiqueta([], "x".repeat(41))).toHaveProperty("erro");
  });

  it("tirar remove só a etiqueta escolhida", () => {
    expect(tirarEtiqueta(["Urgente", "Família"], "Urgente")).toEqual([
      "Família",
    ]);
  });
});
