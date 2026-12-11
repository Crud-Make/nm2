import { describe, expect, it } from "vitest";

import type { ConversaResumo } from "@/api/tipos";

import { situacaoDaCaixa } from "./atendimento";
import {
  janelaAberta,
  motivoDeRecusa,
  sobraDoTexto,
  tiposAceitos,
} from "./limites";

const MB = 1024 * 1024;
const agora = Date.parse("2026-10-23T12:00:00Z");

describe("limite de texto (spec 005, cenário 3)", () => {
  it("WhatsApp conta caracteres, emoji vale um", () => {
    expect(sobraDoTexto("whatsapp", "a".repeat(4096))).toBe(0);
    expect(sobraDoTexto("whatsapp", "😀")).toBe(4095);
  });

  it("Instagram conta bytes em UTF-8", () => {
    expect(sobraDoTexto("instagram", "😀")).toBe(996);
    expect(sobraDoTexto("instagram", "é".repeat(501))).toBe(-2);
  });
});

describe("tipo e tamanho por canal (cenário 5)", () => {
  it("WhatsApp: foto até 5 MB, documento do Office até 100 MB", () => {
    expect(
      motivoDeRecusa("whatsapp", { type: "image/png", size: 5 * MB }),
    ).toBeUndefined();
    expect(
      motivoDeRecusa("whatsapp", { type: "image/png", size: 5 * MB + 1 }),
    ).toBe("Foto acima de 5 MB.");
    const docx =
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document";
    expect(
      motivoDeRecusa("whatsapp", { type: docx, size: 90 * MB }),
    ).toBeUndefined();
    expect(
      motivoDeRecusa("whatsapp", { type: "application/zip", size: 1 }),
    ).toMatch(/não aceito/);
  });

  it("Instagram: só PDF como documento, vídeo até 25 MB", () => {
    expect(
      motivoDeRecusa("instagram", { type: "application/msword", size: 1 }),
    ).toMatch(/só/);
    expect(
      motivoDeRecusa("instagram", { type: "application/pdf", size: 25 * MB }),
    ).toBeUndefined();
    expect(
      motivoDeRecusa("instagram", { type: "video/mp4", size: 26 * MB }),
    ).toBe("Vídeo acima de 25 MB.");
  });

  it("cada opção do clipe filtra o seletor de arquivos", () => {
    expect(tiposAceitos("instagram", "documento")).toBe("application/pdf");
    expect(tiposAceitos("whatsapp", "fotos-e-videos")).toBe(
      "image/jpeg,image/png,video/mp4",
    );
  });
});

describe("quem escreve (cenários 1 e 15)", () => {
  const base: ConversaResumo = {
    id: "c1",
    canal: "whatsapp",
    tipoContato: "lead",
    contato: { id: "k1", nome: "Maria" },
    atendimento: "humano",
    assumidaPor: { id: "eu", nome: "Ana" },
    naoLidas: 0,
    fixada: false,
    favorita: false,
    silenciada: false,
    arquivada: false,
    naoLida: false,
    previa: "Bom dia",
    ultimaMensagemEm: "2026-10-23T11:00:00Z",
    janelaAbertaAte: "2026-10-24T11:00:00Z",
    etiquetas: [],
  };

  it("só quem assumiu, com a janela aberta", () => {
    expect(situacaoDaCaixa(base, "eu", agora)).toBe("escrever");
    expect(situacaoDaCaixa(base, "outro", agora)).toBe("sem-assumir");
    expect(situacaoDaCaixa({ ...base, atendimento: "ia" }, "eu", agora)).toBe(
      "sem-assumir",
    );
  });

  it("janela no passado ou ausente fecha a caixa", () => {
    const vencida = { ...base, janelaAbertaAte: "2026-10-23T11:59:59Z" };
    expect(situacaoDaCaixa(vencida, "eu", agora)).toBe("janela-fechada");
    expect(janelaAberta(undefined, agora)).toBe(false);
  });
});
