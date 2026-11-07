import { describe, expect, it } from "vitest";

import { paraEnvio, primeiraFaltando, visivel, type PerguntaDaPagina } from "./respostas";

const tipo: PerguntaDaPagina = {
  id: "tipo",
  tipo: "escolha_unica",
  titulo: "Tipo do pedido",
  obrigatoria: true,
  opcoes: ["Contrato", "Outro"],
};
const qual: PerguntaDaPagina = {
  id: "qual",
  tipo: "texto_curto",
  titulo: "Qual?",
  obrigatoria: true,
  mostrarSe: { perguntaId: "tipo", igual: "Outro" },
};
const valor: PerguntaDaPagina = {
  id: "valor",
  tipo: "numero",
  titulo: "Valor",
  obrigatoria: false,
};
const aviso: PerguntaDaPagina = { id: "i", tipo: "informacao", titulo: "Leia", obrigatoria: true };

describe("respostas do formulário", () => {
  it("mostrarSe mostra só com a opção igual, também em várias escolhas", () => {
    expect(visivel(qual, {})).toBe(false);
    expect(visivel(qual, { tipo: "Contrato" })).toBe(false);
    expect(visivel(qual, { tipo: "Outro" })).toBe(true);
    expect(visivel(qual, { tipo: ["Contrato", "Outro"] })).toBe(true);
  });

  it("a escondida e a informação não são exigidas", () => {
    const perguntas = [aviso, tipo, qual];
    expect(primeiraFaltando(perguntas, {})).toBe("tipo");
    expect(primeiraFaltando(perguntas, { tipo: "Contrato" })).toBeUndefined();
    expect(primeiraFaltando(perguntas, { tipo: "Outro", qual: "  " })).toBe("qual");
  });

  it("envia só o visível e respondido, número como número", () => {
    const perguntas = [aviso, tipo, qual, valor];
    const respostas = { tipo: "Contrato", qual: "sobrou", valor: "1,5" };
    expect(paraEnvio(perguntas, respostas)).toEqual([
      { perguntaId: "tipo", valor: "Contrato" },
      { perguntaId: "valor", valor: 1.5 },
    ]);
  });
});
