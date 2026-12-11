import { describe, expect, it } from "vitest";

import { nomeDaResposta } from "./arquivos-do-lote";

const resposta = (disposicao: string) =>
  new Response(null, { headers: { "Content-Disposition": disposicao } });

describe("nome do arquivo baixado", () => {
  it("lê o filename* em UTF-8", () => {
    expect(
      nomeDaResposta(
        resposta("attachment; filename*=UTF-8''Peti%C3%A7%C3%A3o.docx"),
        "x.docx",
      ),
    ).toBe("Petição.docx");
  });
  it("filename* mal codificado cai no nome padrão", () => {
    expect(
      nomeDaResposta(
        resposta("attachment; filename*=UTF-8''%E0%A4%A"),
        "padrao.zip",
      ),
    ).toBe("padrao.zip");
  });
  it("sem cabeçalho, o nome padrão", () => {
    expect(nomeDaResposta(new Response(null), "padrao.zip")).toBe("padrao.zip");
  });
});
