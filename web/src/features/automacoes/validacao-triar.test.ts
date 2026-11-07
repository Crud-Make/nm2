import { describe, expect, it } from "vitest";

import type { Acao } from "./api/automacoes";
import { catalogoDeExemplo } from "./mocks/catalogo";
import { PESSOA } from "./mocks/clicknm";
import { rascunhoDe } from "./regra";
import { validar } from "./validacao";

const comPrazo = (prazoDiasUteis?: number) => {
  const acao: Acao = { tipo: "triar", candidatos: [PESSOA], criterio: "rodizio", prazoDiasUteis };
  const r = {
    ...rascunhoDe(undefined, "tarefa"),
    nome: "Triar",
    gatilho: "tarefa.criada" as const,
    acoes: [acao],
  };
  return validar(r, catalogoDeExemplo).acoes[0];
};

// o prazoDiasUteis do triar é opcional e, quando vem, inteiro de 1 a 60 (contrato; o servidor dá 422)
describe("prazo do triar", () => {
  it("aceita vazio, 1 e 60", () => {
    expect([comPrazo(), comPrazo(1), comPrazo(60)]).toEqual([undefined, undefined, undefined]);
  });
  it("recusa 0, 61 e fração", () => {
    for (const n of [0, 61, 1.5]) expect(comPrazo(n)).toBe("Use um prazo de 1 a 60 dias úteis.");
  });
});
