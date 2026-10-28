import { describe, expect, it } from "vitest";

import { cpfMascarado, cpfValido, soDigitos } from "./cpf";

describe("CPF do contato", () => {
  it("aceita com ou sem pontuação quando os verificadores batem", () => {
    expect(cpfValido("529.982.247-25")).toBe(true);
    expect(cpfValido("52998224725")).toBe(true);
    expect(cpfValido("111.444.777-35")).toBe(true);
  });

  it("recusa verificador errado, tamanho errado e dígitos todos iguais", () => {
    expect(cpfValido("529.982.247-24")).toBe(false);
    expect(cpfValido("5299822472")).toBe(false);
    expect(cpfValido("529982247250")).toBe(false);
    expect(cpfValido("111.111.111-11")).toBe(false);
    expect(cpfValido("")).toBe(false);
  });

  it("mostra só o final", () => {
    expect(soDigitos("529.982.247-25")).toBe("52998224725");
    expect(cpfMascarado("25")).toBe("•••.•••.•••-25");
  });
});
