import { describe, expect, it } from "vitest";

import { ErroDaApi } from "@/api/erro";

import { dataDaTroca, erroAoSalvar, estadoEmFrase, origemEmFrase } from "./formatacao";

describe("formatação das chaves", () => {
  it("estado e origem em frase de gente", () => {
    const base = { provedor: "openai" as const };
    expect(estadoEmFrase({ ...base, estado: "configurada", origem: "tela" })).toBe("Configurada");
    expect(estadoEmFrase({ ...base, estado: "faltando", origem: "nenhuma" })).toBe("Faltando");
    expect(estadoEmFrase({ ...base, estado: "invalida", origem: "env" })).toBe(
      "Recusada pelo provedor",
    );
    expect(estadoEmFrase({ ...base, estado: "sem_credito", origem: "tela" })).toBe(
      "Sem crédito no provedor",
    );
    expect(origemEmFrase({ ...base, estado: "configurada", origem: "env" })).toBe(
      "pelo arquivo do servidor",
    );
    expect(origemEmFrase({ ...base, estado: "faltando", origem: "nenhuma" })).toBeUndefined();
  });

  it("data no fuso de São Paulo", () => {
    expect(dataDaTroca("2026-10-28T17:05:00Z")).toBe("28/10/2026 14:05");
  });

  it.each([
    ["o provedor recusou a chave", "O provedor recusou a chave"],
    ["a conta do provedor está sem crédito", "A conta do provedor está sem crédito"],
    [
      "a chave não tem permissão para a base de conhecimento (Embeddings)",
      "A chave não tem permissão para a base de conhecimento (Embeddings)",
    ],
    [
      "o projeto da chave não tem acesso ao modelo gpt-6-luna",
      "O projeto da chave não tem acesso ao modelo gpt-6-luna",
    ],
    [
      "o provedor recusou a chave [etapa Embeddings, modelo text-embedding-3-small, HTTP 401, código invalid_api_key]",
      "O provedor recusou a chave [etapa Embeddings, modelo text-embedding-3-small, HTTP 401, código invalid_api_key]",
    ],
    [undefined, "O provedor recusou a chave"],
    ["", "O provedor recusou a chave"],
  ])("422 com title %j diz o motivo e que a anterior segue valendo", (titulo, motivo) => {
    expect(erroAoSalvar(new ErroDaApi(422, titulo, "x"))).toBe(
      `${motivo}. A chave anterior segue valendo.`,
    );
  });

  it("503 e o resto não culpam a chave", () => {
    expect(erroAoSalvar(new ErroDaApi(503, undefined, "x"))).toContain("Não deu para testar agora");
    expect(
      erroAoSalvar(
        new ErroDaApi(503, "não deu para testar agora [etapa Responses, HTTP 400]", "x"),
      ),
    ).toBe(
      "Não deu para testar agora [etapa Responses, HTTP 400]. Nada foi gravado; tente de novo.",
    );
    expect(erroAoSalvar(new ErroDaApi(500, "falha interna", "x"))).toBe(
      "Não foi possível salvar a chave. Tente de novo.",
    );
  });
});
