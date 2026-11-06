import { describe, expect, it } from "vitest";

import { mesCorrente } from "./formatacao-do-painel";

describe("mês corrente do painel", () => {
  it("vem de America/Sao_Paulo, não do fuso do navegador", () => {
    // 1º de dezembro às 02:00 UTC ainda é 30 de novembro em São Paulo
    expect(mesCorrente(new Date("2026-12-01T02:00:00Z"))).toBe("2026-11");
    expect(mesCorrente(new Date("2026-12-01T03:00:00Z"))).toBe("2026-12");
  });
});
