import { describe, expect, it } from "vitest";

import type { ConversaChat } from "./api/chat";
import { horaDaLista, iniciais, previa, rotuloNaoLidas } from "./formatacao";

const AGORA = new Date("2026-11-01T15:00:00.000Z");

describe("horário do chat", () => {
  it("mostra hora, ontem ou a data no fuso de São Paulo", () => {
    expect(horaDaLista("2026-11-01T15:30:00.000Z", AGORA)).toBe("12:30");
    expect(horaDaLista("2026-10-31T15:00:00.000Z", AGORA)).toBe("Ontem");
    expect(horaDaLista("2026-10-01T15:00:00.000Z", AGORA)).toBe("01/10");
  });

  it("iniciais, não lidas e a prévia", () => {
    expect(iniciais("ana lima")).toBe("AL");
    expect(iniciais("   ")).toBe("?");
    expect(rotuloNaoLidas(1)).toBe("1 não lida");
    expect(rotuloNaoLidas(2)).toBe("2 não lidas");
    const canal = { tipo: "canal", ultimaMensagem: undefined } as ConversaChat;
    expect(previa(canal)).toBe("Canal criado — envie a primeira mensagem");
    expect(previa({ ...canal, tipo: "grupo" })).toBe("Nenhuma mensagem ainda");
    expect(
      previa({ ...canal, ultimaMensagem: { id: "1", texto: "", tipo: "audio", criadaEm: "" } }),
    ).toBe("Mensagem de voz");
  });
});
