import { describe, expect, it } from "vitest";

import { LISTA, LISTA_2, PASTA, espaco } from "../../teste/dados";
import { configDoTipo, niveisDaArvore, rotuloDoDono } from "./config";

describe("configDoTipo", () => {
  it("manda só as propriedades do tipo, mesmo que o servidor devolva todos os padrões", () => {
    const doServidor = {
      moeda: "BRL",
      varias: false,
      maximo: 5,
      modo: "manual" as const,
      casas: 2,
    };
    expect(configDoTipo("numero", doServidor)).toEqual({ casas: 2 });
    expect(configDoTipo("avaliacao", doServidor)).toEqual({ maximo: 5 });
    expect(configDoTipo("texto", doServidor)).toBeUndefined();
  });

  it("dá o padrão ao tipo novo e tira a lista da relação quando é qualquer uma", () => {
    expect(configDoTipo("moeda", {})).toEqual({ moeda: "BRL" });
    expect(configDoTipo("etiquetas", {})).toEqual({ opcoes: [] });
    expect(configDoTipo("relacao", { listaId: undefined })).toEqual({});
    expect(configDoTipo("relacao", { listaId: LISTA })).toEqual({ listaId: LISTA });
  });
});

describe("níveis da árvore", () => {
  it("lista escritório, espaço, pasta e listas, e nomeia o dono pelo nó", () => {
    const nos = niveisDaArvore([espaco()]);
    expect(nos.map((n) => n.rotulo)).toEqual([
      "Escritório (só onde for acrescentado)",
      "Espaço Equipe",
      "Pasta Pasta exemplo",
      "Lista Lista da pasta",
      "Lista Entrada",
    ]);
    expect(rotuloDoDono({ tipo: "pasta", id: PASTA }, nos)).toBe("Pasta Pasta exemplo");
    expect(rotuloDoDono({ tipo: "lista", id: LISTA_2 }, nos)).toBe("Lista Lista da pasta");
    expect(rotuloDoDono({ tipo: "espaco", id: "e0000000-0000-4000-8000-000000000099" }, nos)).toBe(
      "Espaço",
    );
  });
});
