import { describe, expect, it } from "vitest";

import type { ResultadoDaBusca } from "./api/busca";
import { agrupar, mensagemDoMotivo } from "./rotulos";

const r = (tipo: ResultadoDaBusca["tipo"], id: string): ResultadoDaBusca => ({
  tipo,
  id,
  titulo: id,
  trecho: "",
  refId: null,
  quando: null,
});

describe("busca-global", () => {
  it("agrupa na ordem do NM ONE e esconde grupo vazio", () => {
    const grupos = agrupar([r("mensagem", "1"), r("processo", "2"), r("mensagem", "3")]);
    expect(grupos.map(([t, l]) => [t, l.length])).toEqual([
      ["processo", 1],
      ["mensagem", 2],
    ]);
  });

  it("sem chave da IA avisa que o texto segue", () => {
    expect(mensagemDoMotivo("sem_chave")).toContain("busca por texto continua");
    expect(mensagemDoMotivo("outro")).toContain("Tente de novo");
  });
});
