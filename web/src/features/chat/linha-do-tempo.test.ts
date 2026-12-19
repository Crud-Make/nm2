import { describe, expect, it } from "vitest";

import type { MensagemChat } from "./api/mensagens";
import { filtrarPorTexto, intercalar, rotuloDoDia } from "./linha-do-tempo";

const msg = (id: string, criadaEm: string, texto = id): MensagemChat =>
  ({ id, conversaId: "c", texto, tipo: "texto", mencionados: [], criadaEm }) as MensagemChat;

describe("linha do tempo da pasta (spec 074, item 8)", () => {
  it("rótulo do dia no fuso de São Paulo", () => {
    expect(rotuloDoDia("2026-05-15T12:00:00Z")).toBe("sexta-feira, 15 de maio");
    // 01:00 UTC do dia 16 ainda é dia 15 em São Paulo
    expect(rotuloDoDia("2026-05-16T01:00:00Z")).toBe("sexta-feira, 15 de maio");
  });

  it("intercala eventos entre mensagens por data e hora, com separador por dia", () => {
    const itens = intercalar(
      [msg("m1", "2026-05-15T12:00:00Z"), msg("m2", "2026-05-18T13:00:00Z")],
      [
        { id: "e1", quando: "2026-05-15T12:30:00Z", texto: "Você alterou o status" },
        { id: "e2", quando: "2026-05-18T12:00:00Z", texto: "Ana anexou RG" },
      ],
    );
    expect(itens.map((i) => (i.tipo === "dia" ? i.rotulo : i.chave))).toEqual([
      "sexta-feira, 15 de maio",
      "m1",
      "ev-e1",
      "segunda-feira, 18 de maio",
      "ev-e2",
      "m2",
    ]);
  });

  it("busca filtra pelo texto sem acento", () => {
    const ms = [
      msg("a", "2026-05-15T12:00:00Z", "Laudo médico"),
      msg("b", "2026-05-15T12:00:00Z", "RG"),
    ];
    expect(filtrarPorTexto(ms, "medico").map((m) => m.id)).toEqual(["a"]);
    expect(filtrarPorTexto(ms, " ")).toHaveLength(2);
  });
});
