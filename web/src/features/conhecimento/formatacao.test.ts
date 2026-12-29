import { describe, expect, it } from "vitest";

import type { Material } from "./api/conhecimento";
import { dataNoAr, estadoEmFrase, podeIndexarDeNovo, situacaoEmFrase } from "./formatacao";

const base: Material = {
  id: "1",
  nome: "Exemplo",
  tipo: "faq",
  estado: "pronta",
  criadaEm: "2026-10-20T13:00:00Z",
  atualizadaEm: "2026-10-20T13:00:00Z",
  restritaDirecao: false,
  areas: [],
  situacao: "nao_validada",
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
    expect(estadoEmFrase({ ...base, estado: "sem_credencial" }).frase).not.toMatch(/\bIA\b/);
  });

  it("situação em texto, com a data no formato brasileiro", () => {
    expect(situacaoEmFrase(base)).toBe("Não validada");
    expect(situacaoEmFrase({ ...base, situacao: "oficial", valeAte: "2026-12-31" })).toBe(
      "Oficial, vale até 31/12/2026",
    );
    expect(situacaoEmFrase({ ...base, situacao: "historica", valeAte: "2026-03-10" })).toBe(
      "Histórica, valeu até 10/03/2026",
    );
  });

  it("indexar de novo só quando falhou, sem chave ou lida em parte", () => {
    expect(podeIndexarDeNovo({ ...base, estado: "falhou" })).toBe(true);
    expect(podeIndexarDeNovo({ ...base, estado: "sem_credencial" })).toBe(true);
    expect(podeIndexarDeNovo({ ...base, estado: "pronta" })).toBe(false);
    expect(podeIndexarDeNovo({ ...base, motivo: "Lida em parte." })).toBe(true);
    expect(podeIndexarDeNovo({ ...base, estado: "sem_texto" })).toBe(false);
  });

  it("data no ar no fuso de São Paulo", () => {
    expect(dataNoAr({ ...base, indexadaEm: "2026-10-20T13:30:00Z" })).toBe("20/10/2026, 10:30");
    expect(dataNoAr(base)).toBe("—");
  });
});
