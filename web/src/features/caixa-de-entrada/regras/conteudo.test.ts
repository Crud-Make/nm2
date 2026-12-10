import { describe, expect, it } from "vitest";

import { conteudoDaMensagem } from "./conteudo";

describe("conteudoDaMensagem", () => {
  it("mostra texto como texto", () => {
    expect(conteudoDaMensagem({ tipo: "texto", texto: "Oi" })).toEqual({
      tipo: "texto",
      texto: "Oi",
    });
  });

  it("mídia com o arquivo descrito vira mídia, com a legenda", () => {
    const midia = {
      disponivel: true,
      mime: "image/jpeg",
      tamanho: 100,
      legenda: "Segue a foto",
    };
    expect(conteudoDaMensagem({ tipo: "imagem", midia })).toEqual({
      tipo: "midia",
      tipoDeMidia: "imagem",
      midia,
      legenda: "Segue a foto",
    });
    const semLegenda = {
      disponivel: true,
      mime: "application/pdf",
      tamanho: 100,
    };
    expect(
      conteudoDaMensagem({ tipo: "documento", texto: "", midia: semLegenda }),
    ).toMatchObject({
      tipo: "midia",
      legenda: undefined,
    });
  });

  it("sem a mídia descrita, continua rótulo com a legenda quando houver", () => {
    expect(conteudoDaMensagem({ tipo: "imagem" })).toEqual({
      tipo: "rotulo",
      rotulo: "Imagem",
      legenda: undefined,
    });
    expect(
      conteudoDaMensagem({ tipo: "documento", texto: "contrato.pdf" }),
    ).toEqual({
      tipo: "rotulo",
      rotulo: "Documento",
      legenda: "contrato.pdf",
    });
    expect(conteudoDaMensagem({ tipo: "story_resposta" })).toMatchObject({
      rotulo: "Resposta a um story",
    });
  });

  it("marca a apagada pelo cliente", () => {
    expect(conteudoDaMensagem({ tipo: "apagada" })).toEqual({
      tipo: "apagada",
    });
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
