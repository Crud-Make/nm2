import { describe, expect, it } from "vitest";

import { formatarTelefone, rotuloDoContato, ultimaAtividade } from "./formatacao";

describe("formatação da lista de contatos", () => {
  it("formata o telefone brasileiro e deixa o de fora com o +", () => {
    expect(formatarTelefone("5532984793302")).toBe("+55 (32) 98479-3302");
    expect(formatarTelefone("553233334444")).toBe("+55 (32) 3333-4444");
    expect(formatarTelefone("14155550100")).toBe("+14155550100");
  });

  it("contato sem nome nunca mostra o id da Meta", () => {
    expect(rotuloDoContato({ nome: " ", telefone: "5532984793302" })).toBe("+55 (32) 98479-3302");
    expect(rotuloDoContato({ nome: "" })).toBe("Sem nome");
  });

  it("última atividade: hoje e ontem com a hora, antes disso a data", () => {
    const agora = new Date("2026-11-20T15:00:00-03:00");
    expect(ultimaAtividade("2026-11-20T09:05:00-03:00", agora)).toBe("Hoje, 09:05");
    expect(ultimaAtividade("2026-11-19T22:10:00-03:00", agora)).toBe("Ontem, 22:10");
    expect(ultimaAtividade("2026-11-02T10:00:00-03:00", agora)).toBe("02/11/2026");
  });
});
