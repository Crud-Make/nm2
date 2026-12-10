import { describe, expect, it } from "vitest";

import type { RespostaRapida } from "../api/respostas-rapidas";
import {
  filtrarRespostas,
  nomeParaResposta,
  temVariavelDeNome,
  termoDoMenu,
  trocarVariaveis,
} from "./resposta-rapida";

function resposta(titulo: string, atalho?: string): RespostaRapida {
  return {
    id: titulo,
    titulo,
    texto: "x",
    atalho,
    compartilhada: false,
    criadaEm: "2026-11-18T12:00:00Z",
    atualizadaEm: "2026-11-18T12:00:00Z",
  };
}

describe("termo do menu", () => {
  it("abre com / no começo e sem espaço", () => {
    expect(termoDoMenu("/")).toBe("");
    expect(termoDoMenu("/Doc")).toBe("Doc");
    expect(termoDoMenu("/doc x")).toBeNull();
    expect(termoDoMenu("olá /doc")).toBeNull();
    expect(termoDoMenu("")).toBeNull();
  });
});

describe("filtro", () => {
  it("filtra por trecho do título ou do atalho, sem caixa", () => {
    const lista = [
      resposta("Documentos pedidos", "docs"),
      resposta("Endereço", "end"),
    ];
    expect(filtrarRespostas(lista, "PEDI").map((r) => r.titulo)).toEqual([
      "Documentos pedidos",
    ]);
    expect(filtrarRespostas(lista, "end").map((r) => r.titulo)).toEqual([
      "Endereço",
    ]);
    expect(filtrarRespostas(lista, "")).toHaveLength(2);
  });
});

describe("variáveis", () => {
  it("troca nome e primeiro nome, tolerando espaço e caixa", () => {
    const texto = "Olá {{ Primeiro_Nome }}, confirma {{nome}}? {{empresa}}";
    expect(trocarVariaveis(texto, "Beatriz Souza")).toEqual({
      texto: "Olá Beatriz, confirma Beatriz Souza? {{empresa}}",
      faltouNome: false,
    });
  });

  it("sem nome, o literal fica e avisa", () => {
    expect(trocarVariaveis("Olá {{nome}}", undefined)).toEqual({
      texto: "Olá {{nome}}",
      faltouNome: true,
    });
    expect(trocarVariaveis("Bom dia", undefined).faltouNome).toBe(false);
    expect(temVariavelDeNome("Olá {{ nome }}")).toBe(true);
    expect(temVariavelDeNome("Olá Beatriz")).toBe(false);
  });

  it("identificador técnico ou rótulo de sem nome nunca vira nome", () => {
    expect(nomeParaResposta("Beatriz Souza")).toBe("Beatriz Souza");
    expect(nomeParaResposta("Contato 5431@lid")).toBeUndefined();
    expect(nomeParaResposta("+55 11 99999-0000")).toBeUndefined();
    expect(nomeParaResposta("Cliente do WhatsApp")).toBeUndefined();
    expect(nomeParaResposta("  ")).toBeUndefined();
  });
});
