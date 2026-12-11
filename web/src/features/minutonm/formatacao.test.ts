import { describe, expect, it } from "vitest";

import {
  estadoDoDocumento,
  formatarCusto,
  formatarDataHora,
  formatarDuracao,
  formatarTamanho,
} from "./formatacao";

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
  it("duração em horas e minutos", () => {
    expect(formatarDuracao(4320)).toBe("1 h 12 min");
    expect(formatarDuracao(7200)).toBe("2 h");
    expect(formatarDuracao(509)).toBe("8 min");
    expect(formatarDuracao(42)).toBe("menos de 1 min");
  });
  it("áudio e vídeo em extração aparecem transcrevendo", () => {
    expect(estadoDoDocumento({ estado: "extraindo", origem: "video" })).toBe(
      "Transcrevendo…",
    );
    expect(estadoDoDocumento({ estado: "extraindo", origem: "pdf" })).toBe(
      "Lendo o texto",
    );
    expect(estadoDoDocumento({ estado: "ilegivel", origem: "audio" })).toBe(
      "Ilegível",
    );
  });
});
