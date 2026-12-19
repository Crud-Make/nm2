import { describe, expect, it } from "vitest";

import type { ConversaResumo, Mensagem } from "@/api/tipos";

import { gestoDaPassagem, ultimaFalaDoCliente } from "./passagem";

const base: ConversaResumo = {
  id: "c1",
  canal: "whatsapp",
  tipoContato: "lead",
  contato: { id: "k", nome: "Maria" },
  previa: "",
  ultimaMensagemEm: "2026-10-23T12:00:00Z",
  naoLidas: 0,
  fixada: false,
  favorita: false,
  silenciada: false,
  arquivada: false,
  naoLida: false,
  atendimento: "aguardando_humano",
  etiquetas: [],
  motivo: "Cliente quer negociar",
};

describe("gestoDaPassagem", () => {
  it("sem dono: assumir", () => {
    expect(gestoDaPassagem(base, "eu")).toEqual({ tipo: "assumir" });
  });
  it("dono sou eu: nada", () => {
    const c = { ...base, assumidaPor: { id: "eu", nome: "Ana" } };
    expect(gestoDaPassagem(c, "eu")).toEqual({ tipo: "nenhum" });
  });
  it("dono é outro: diz quem", () => {
    const c = { ...base, assumidaPor: { id: "x", nome: "Fulano" } };
    expect(gestoDaPassagem(c, "eu")).toEqual({
      tipo: "com-outro",
      nome: "Fulano",
    });
  });
  it("opt-out provável só oferece ver a conversa", () => {
    expect(
      gestoDaPassagem({ ...base, motivo: "Pediu para PARAR" }, "eu").tipo,
    ).toBe("ver-conversa");
    expect(
      gestoDaPassagem({ ...base, motivo: "Possível opt-out" }, "eu").tipo,
    ).toBe("ver-conversa");
  });
});

describe("ultimaFalaDoCliente", () => {
  const msg = (direcao: Mensagem["direcao"], texto: string): Mensagem => ({
    id: texto,
    direcao,
    tipo: "texto",
    texto,
    status: "recebida",
    enviadaEm: "2026-10-23T12:00:00Z",
  });
  it("pega a última recebida", () => {
    expect(
      ultimaFalaDoCliente([
        msg("recebida", "a"),
        msg("recebida", "b"),
        msg("enviada", "c"),
      ]),
    ).toBe("b");
  });
  it("sem fala do cliente: nada", () => {
    expect(ultimaFalaDoCliente([msg("enviada", "c")])).toBeUndefined();
  });
});
