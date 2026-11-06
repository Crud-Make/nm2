import { describe, expect, it } from "vitest";

import { blocoDepois, blocosParaGravar, mudarBloco, problemaDaDescricao } from "./descricao";

const b = (id: string, texto = "x") => ({ id, tipo: "paragrafo" as const, texto });

describe("descrição em blocos", () => {
  it("insere depois do bloco e muda só o bloco pedido", () => {
    const blocos = blocoDepois([b("1"), b("3")], "1", b("2"));
    expect(blocos.map((x) => x.id)).toEqual(["1", "2", "3"]);
    expect(mudarBloco(blocos, "2", { tipo: "titulo" })[1]?.tipo).toBe("titulo");
  });

  it("não grava bloco vazio", () => {
    expect(blocosParaGravar([b("1", " "), b("2")]).map((x) => x.id)).toEqual(["2"]);
  });

  it("acusa os limites do contrato", () => {
    expect(problemaDaDescricao([b("1", "a".repeat(10_001))])).toMatch(/10 mil/);
    const muitos = Array.from({ length: 11 }, (_, i) => b(String(i), "a".repeat(9_500)));
    expect(problemaDaDescricao(muitos)).toMatch(/100 mil/);
    expect(problemaDaDescricao([b("1")])).toBeUndefined();
  });
});
