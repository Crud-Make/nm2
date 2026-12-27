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

  it("422 e 503 viram a frase da spec", () => {
    expect(erroAoSalvar(new ErroDaApi(422, undefined, "x"))).toContain("recusou a chave");
    const semCredito = new ErroDaApi(422, "a conta do provedor está sem crédito", "x");
    expect(erroAoSalvar(semCredito)).toContain("sem crédito");
    expect(erroAoSalvar(semCredito)).not.toContain("recusou");
    expect(erroAoSalvar(new ErroDaApi(503, undefined, "x"))).toContain("Não deu para testar agora");
  });
});
