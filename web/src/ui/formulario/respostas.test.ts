import { describe, expect, it } from "vitest";

import {
  paginasVisiveis,
  paraEnvio,
  primeiraFaltando,
  visivel,
  type PerguntaDaPagina,
} from "./respostas";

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
    expect(paraEnvio(perguntas, respostas)).toEqual({
      respostas: [
        { perguntaId: "tipo", valor: "Contrato" },
        { perguntaId: "valor", valor: 1.5 },
      ],
      arquivos: [],
    });
  });

  it("arquivo e assinatura vão à parte, apontados pelo arquivoIndice na ordem", () => {
    const doc: PerguntaDaPagina = { id: "doc", tipo: "arquivo", titulo: "Doc", obrigatoria: true };
    const ass: PerguntaDaPagina = {
      id: "ass",
      tipo: "assinatura",
      titulo: "Ass",
      obrigatoria: true,
    };
    const pdf = new File(["x"], "contrato.pdf", { type: "application/pdf" });
    const png = new File(["y"], "assinatura.png", { type: "image/png" });
    expect(primeiraFaltando([doc, ass], { doc: pdf })).toBe("ass");
    expect(paraEnvio([ass, doc, valor], { doc: pdf, ass: png, valor: "2" })).toEqual({
      respostas: [
        { perguntaId: "ass", arquivoIndice: 0 },
        { perguntaId: "doc", arquivoIndice: 1 },
        { perguntaId: "valor", valor: 2 },
      ],
      arquivos: [png, pdf],
    });
  });

  it("as páginas são só as que têm pergunta visível, em ordem", () => {
    const segunda = { ...qual, pagina: 2 };
    expect(paginasVisiveis([tipo, segunda, { ...valor, pagina: 1 }], {})).toEqual([0, 1]);
    expect(paginasVisiveis([tipo, segunda], { tipo: "Outro" })).toEqual([0, 2]);
    expect(paginasVisiveis([], {})).toEqual([0]);
  });
});
