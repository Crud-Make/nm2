import { describe, expect, it } from "vitest";

import type { ConversaResumo } from "@/api/tipos";

import { acaoDeAtendimento, quemCuida } from "./atendimento";

const EU = "eu";
const base: ConversaResumo = {
  id: "c1",
  canal: "whatsapp",
  tipoContato: "lead",
  contato: { id: "k1", nome: "Maria" },
  previa: "Oi",
  ultimaMensagemEm: "2026-10-23T12:00:00Z",
  naoLidas: 0,
  fixada: false,
  favorita: false,
  silenciada: false,
  arquivada: false,
  naoLida: false,
  atendimento: "ia",
  etiquetas: [],
};

describe("acaoDeAtendimento", () => {
  it("automático cuidando ou pedindo ajuda: Assumir", () => {
    expect(acaoDeAtendimento(base, EU)).toEqual({ tipo: "assumir" });
    expect(
      acaoDeAtendimento(
        { ...base, atendimento: "aguardando_humano", motivo: "pediu humano" },
        EU,
      ),
    ).toEqual({
      tipo: "assumir",
    });
  });

  it("eu assumi: Devolver ao automático", () => {
    const minha = {
      ...base,
      atendimento: "humano" as const,
      assumidaPor: { id: EU, nome: "Ana" },
    };
    expect(acaoDeAtendimento(minha, EU)).toEqual({ tipo: "devolver" });
    expect(quemCuida(minha, EU)).toBe("Você");
  });

  it("outro assumiu: mostra quem, sem botão", () => {
    const deOutro = {
      ...base,
      atendimento: "humano" as const,
      assumidaPor: { id: "x", nome: "Dr. Paulo" },
    };
    expect(acaoDeAtendimento(deOutro, EU)).toEqual({
      tipo: "com-outro",
      nome: "Dr. Paulo",
    });
    expect(quemCuida(deOutro, EU)).toBe("Dr. Paulo");
  });

  it("selo de quem cuida", () => {
    expect(quemCuida(base, EU)).toBeUndefined();
    expect(quemCuida({ ...base, atendimento: "aguardando_humano" }, EU)).toBe(
      "Precisa de você",
    );
  });
});
