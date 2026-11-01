import { describe, expect, it } from "vitest";

import {
  diasNaEtapa,
  iniciais,
  paradoHaDias,
  primeiroNome,
  rotuloDosDias,
  tomDaColuna,
} from "./regras";

describe("regras do cartão", () => {
  it("conta dias corridos e destaca quem parou fora do fechamento", () => {
    const agora = Date.parse("2026-11-01T15:00:00.000Z");
    expect(diasNaEtapa("2026-11-01T10:00:00.000Z", agora)).toBe(0);
    expect(rotuloDosDias(0)).toBe("hoje");
    expect(diasNaEtapa("2026-10-24T10:00:00.000Z", agora)).toBe(8);
    expect(rotuloDosDias(8)).toBe("8d");
    expect(paradoHaDias(7, "lead_novo")).toBe(true);
    expect(paradoHaDias(7, "fechamento")).toBe(false);
    expect(paradoHaDias(6, "lead_novo")).toBe(false);
  });

  it("iniciais de duas letras, telefone sem nome vira ?, e o responsável entra pelo primeiro nome", () => {
    expect(iniciais("Maria Exemplo")).toBe("ME");
    expect(iniciais("")).toBe("?");
    expect(primeiroNome("Ana Lima")).toBe("Ana");
  });

  it("a sexta etapa repete o tom 5", () => {
    expect(tomDaColuna(0)).toBe("var(--funil-1)");
    expect(tomDaColuna(4)).toBe("var(--funil-5)");
    expect(tomDaColuna(5)).toBe("var(--funil-5)");
    expect(tomDaColuna(9)).toBe("var(--funil-5)");
  });
});
