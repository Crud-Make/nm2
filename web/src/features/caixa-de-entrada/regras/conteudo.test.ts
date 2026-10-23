import { describe, expect, it } from "vitest";

import { conteudoDaMensagem } from "./conteudo";

describe("conteudoDaMensagem", () => {
  it("mostra texto como texto", () => {
    expect(conteudoDaMensagem({ tipo: "texto", texto: "Oi" })).toEqual({
      tipo: "texto",
      texto: "Oi",
    });
  });

  it("mostra mídia como rótulo, com a legenda quando houver", () => {
    expect(conteudoDaMensagem({ tipo: "imagem" })).toEqual({
      tipo: "rotulo",
      rotulo: "Imagem",
      legenda: undefined,
    });
    expect(conteudoDaMensagem({ tipo: "documento", texto: "contrato.pdf" })).toEqual({
      tipo: "rotulo",
      rotulo: "Documento",
      legenda: "contrato.pdf",
    });
    expect(conteudoDaMensagem({ tipo: "story_resposta" })).toMatchObject({
      rotulo: "Resposta a um story",
    });
  });

  it("marca a apagada pelo cliente", () => {
    expect(conteudoDaMensagem({ tipo: "apagada" })).toEqual({ tipo: "apagada" });
  });

  it("tipo desconhecido vira mensagem não suportada, sem quebrar", () => {
    expect(conteudoDaMensagem({ tipo: "enquete_nova" })).toMatchObject({
      rotulo: "Mensagem não suportada",
    });
    expect(conteudoDaMensagem({ tipo: "toString" })).toMatchObject({
      rotulo: "Mensagem não suportada",
    });
  });
});
