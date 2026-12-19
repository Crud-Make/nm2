import { describe, expect, it } from "vitest";

import type { Mensagem } from "@/api/tipos";

import { organizarHistorico } from "./agrupamento";

function mensagem(
  id: string,
  direcao: Mensagem["direcao"],
  enviadaEm: string,
): Mensagem {
  return {
    id,
    direcao,
    tipo: "texto",
    texto: id,
    status: "entregue",
    enviadaEm,
  };
}

describe("organizarHistorico", () => {
  it("agrupa mensagens seguidas do mesmo lado e abre o dia no separador", () => {
    const linhas = organizarHistorico([
      mensagem("a", "recebida", "2026-10-22T10:00:00"),
      mensagem("b", "recebida", "2026-10-22T10:01:00"),
      mensagem("c", "enviada", "2026-10-22T10:02:00"),
      mensagem("d", "enviada", "2026-10-23T09:00:00"),
    ]);
    expect(linhas.map((l) => [l.abreODia, l.inicioDoGrupo])).toEqual([
      [true, true],
      [false, false],
      [false, true],
      [true, true],
    ]);
  });
});
