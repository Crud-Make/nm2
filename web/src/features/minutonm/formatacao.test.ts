import { describe, expect, it } from "vitest";

import { formatarCusto, formatarDataHora, formatarTamanho } from "./formatacao";

describe("formatação do MinutoNM", () => {
  it("data no fuso de São Paulo, dd/mm/aaaa hh:mm", () => {
    expect(formatarDataHora("2026-10-25T13:05:00Z")).toBe("25/10/2026 10:05");
  });
  it("custo em reais a partir dos centavos", () => {
    expect(formatarCusto(1234.5)).toBe("R$ 12,35");
    expect(formatarCusto(null)).toBe("—");
  });
  it("tamanho em KB ou MB", () => {
    expect(formatarTamanho(2048)).toBe("2 KB");
    expect(formatarTamanho(3.5 * 1024 * 1024)).toBe("3,5 MB");
  });
});
