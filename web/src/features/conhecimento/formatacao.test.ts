import { describe, expect, it } from "vitest";

import type { Material } from "./api/conhecimento";
import {
  dataNoAr,
  estadoEmFrase,
  podeIndexarDeNovo,
  problemaDoArquivo,
} from "./formatacao";

const base: Material = {
  id: "1",
  nome: "Exemplo",
  tipo: "faq",
  estado: "pronta",
  criadaEm: "2026-10-20T13:00:00Z",
  atualizadaEm: "2026-10-20T13:00:00Z",
};

describe("formatação do conhecimento", () => {
  it("estado em frase de gente, com o motivo da API", () => {
    expect(estadoEmFrase(base).frase).toBe("Pronta para o Caco");
    const semTexto = estadoEmFrase({
      ...base,
      estado: "sem_texto",
      motivo: "Só imagem.",
    });
    expect(semTexto).toEqual({
      frase: "Sem texto para ler",
      motivo: "Só imagem.",
    });
    expect(
      estadoEmFrase({ ...base, estado: "sem_credencial" }).frase,
    ).not.toMatch(/\bIA\b/);
  });

  it("indexar de novo só quando falhou ou sem chave", () => {
    expect(podeIndexarDeNovo({ ...base, estado: "falhou" })).toBe(true);
    expect(podeIndexarDeNovo({ ...base, estado: "sem_credencial" })).toBe(true);
    expect(podeIndexarDeNovo({ ...base, estado: "pronta" })).toBe(false);
    expect(podeIndexarDeNovo({ ...base, estado: "sem_texto" })).toBe(false);
  });

  it("data no ar no fuso de São Paulo", () => {
    expect(dataNoAr({ ...base, indexadaEm: "2026-10-20T13:30:00Z" })).toBe(
      "20/10/2026, 10:30",
    );
    expect(dataNoAr(base)).toBe("—");
  });

  it("recusa arquivo grande ou de tipo não aceito antes de enviar", () => {
    const grande = new File(["x"], "a.pdf");
    Object.defineProperty(grande, "size", { value: 21 * 1024 * 1024 });
    expect(problemaDoArquivo(grande)).toContain("20 MB");
    expect(problemaDoArquivo(new File(["x"], "a.docx"))).toContain(
      "PDF ou TXT",
    );
    expect(problemaDoArquivo(new File(["x"], "a.md"))).toBeUndefined();
  });
});
