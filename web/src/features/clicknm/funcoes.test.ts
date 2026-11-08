import { describe, expect, it } from "vitest";

import type { Funcao } from "./api/funcoes";
import { prazoDaLimpeza } from "./componentes/lixeira";
import { textoDaCascata, vaoJunto } from "./funcoes";

const funcao = (
  chave: Funcao["chave"],
  nome: string,
  ligada: boolean,
  dependeDe: string[] = [],
) => ({
  chave,
  nome,
  ligada,
  herdada: true,
  dependeDe,
});

const CATALOGO: Funcao[] = [
  funcao("estimativa", "Estimativa", false),
  funcao("sprints", "Sprints", false, ["estimativa"]),
  funcao("tags", "Tags", true),
];

describe("cascata das funções", () => {
  it("ligar Sprints com Estimativa desligada leva a Estimativa junto", () => {
    expect(vaoJunto(CATALOGO, "sprints", true).map((f) => f.chave)).toEqual(["estimativa"]);
  });

  it("desligar Estimativa com Sprints ligada desliga Sprints junto", () => {
    const ligadas = CATALOGO.map((f) => ({ ...f, ligada: true }));
    expect(vaoJunto(ligadas, "estimativa", false).map((f) => f.chave)).toEqual(["sprints"]);
  });

  it("sem dependência não leva nada junto", () => {
    expect(vaoJunto(CATALOGO, "tags", false)).toEqual([]);
  });

  it("o aviso usa os nomes da API", () => {
    expect(textoDaCascata(CATALOGO, ["estimativa"], ["tags"])).toBe(
      "Ligou também: Estimativa. Desligou também: Tags.",
    );
    expect(textoDaCascata(CATALOGO, [], [])).toBeUndefined();
  });
});

describe("prazo da lixeira", () => {
  it("diz quantos dias restam e o dia em que apaga", () => {
    expect(prazoDaLimpeza(12)).toBe("restam 12 dias");
    expect(prazoDaLimpeza(1)).toBe("resta 1 dia");
    expect(prazoDaLimpeza(0)).toBe("apaga hoje");
  });
});
