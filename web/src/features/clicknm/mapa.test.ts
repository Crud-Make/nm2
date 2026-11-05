import { describe, expect, it } from "vitest";

import {
  entradasDe,
  mapaInicial,
  montarMapa,
  problemaDoRascunho,
  rascunhoDe,
  statusQueSaem,
} from "./mapa";
import { A_FAZER, ANDAMENTO, FEITO, STATUS, status } from "./teste/dados";

describe("mapa dos status que saem", () => {
  it("acha os que saíram e sugere o do mesmo grupo", () => {
    const rascunho = rascunhoDe(STATUS).filter((r) => r.id !== ANDAMENTO);
    const revisao = { chave: "novo", nome: "Revisão", cor: "#6b7280", grupo: "ativo" as const };
    const destinos = [...rascunho, revisao];
    const saem = statusQueSaem(STATUS, destinos);
    expect(saem.map((s) => s.id)).toEqual([ANDAMENTO]);
    const escolhas = mapaInicial(saem, destinos);
    expect(escolhas).toEqual({ [ANDAMENTO]: "novo" });
    expect(montarMapa(saem, escolhas, destinos)).toEqual([
      { deStatusId: ANDAMENTO, paraNome: "Revisão" },
    ]);
  });

  it("prefere o destino de mesmo nome e manda id quando ele já existe", () => {
    const saindo = status("velho", "Concluído", "fechado");
    const destinos = rascunhoDe(STATUS);
    const escolhas = mapaInicial([saindo], destinos);
    expect(montarMapa([saindo], escolhas, destinos)).toEqual([
      { deStatusId: "velho", paraStatusId: FEITO },
    ]);
  });

  it("sem destino escolhido, o item fica fora (o servidor devolve 422 com o que falta)", () => {
    expect(montarMapa([status("x", "X", "ativo")], {}, rascunhoDe(STATUS))).toEqual([]);
  });
});

describe("rascunho", () => {
  it("grava na ordem dos grupos, sem id nos novos", () => {
    const rascunho = [
      ...rascunhoDe(STATUS),
      { chave: "n", nome: " Novo ", cor: "#000000", grupo: "nao_iniciado" as const },
    ];
    expect(entradasDe(rascunho).map((e) => [e.nome, e.id])).toEqual([
      ["A fazer", A_FAZER],
      ["Novo", undefined],
      ["Em andamento", ANDAMENTO],
      ["Concluído", FEITO],
    ]);
  });

  it("exige Não iniciado, Fechado, nome e nome sem repetir", () => {
    const base = rascunhoDe(STATUS);
    expect(problemaDoRascunho(base)).toBeUndefined();
    expect(problemaDoRascunho(base.filter((r) => r.grupo !== "fechado"))).toBe(
      "Fechado precisa de ao menos um status",
    );
    expect(problemaDoRascunho(base.filter((r) => r.grupo !== "nao_iniciado"))).toBe(
      "Não iniciado precisa de ao menos um status",
    );
    expect(
      problemaDoRascunho([...base, { ...base[0]!, chave: "dup", id: undefined, nome: "a FAZER" }]),
    ).toBe('Há dois status com o nome "a fazer"');
  });
});
