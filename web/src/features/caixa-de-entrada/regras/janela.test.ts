import { describe, expect, it } from "vitest";

import {
  duracaoCurta,
  motivoDoEnvioBloqueado,
  relogioDaJanela,
} from "./janela";

const agora = Date.parse("2026-10-23T12:00:00Z");
const em = (min: number) => new Date(agora + min * 60_000).toISOString();

describe("relogioDaJanela", () => {
  it("mostra horas e minutos, sem destaque acima de 2 h", () => {
    expect(relogioDaJanela(em(190), agora)).toEqual({
      texto: "Janela fecha em 3h10",
      emDestaque: false,
    });
  });
  it("2 h ou menos fica em destaque", () => {
    expect(relogioDaJanela(em(130), agora)).toEqual({
      texto: "Janela fecha em 2h10",
      emDestaque: false,
    });
    expect(relogioDaJanela(em(120), agora)?.emDestaque).toBe(true);
    expect(relogioDaJanela(em(35), agora)?.texto).toBe(
      "Janela fecha em 35 min",
    );
  });
  it("menos de 1 min", () => {
    expect(
      relogioDaJanela(new Date(agora + 30_000).toISOString(), agora),
    ).toEqual({
      texto: "Janela fecha em menos de 1 min",
      emDestaque: true,
    });
  });
  it("fechada ou sem data: sem relógio", () => {
    expect(relogioDaJanela(em(-1), agora)).toBeUndefined();
    expect(relogioDaJanela(undefined, agora)).toBeUndefined();
  });
});

describe("motivoDoEnvioBloqueado", () => {
  it("janela fechada diz há quanto tempo", () => {
    expect(motivoDoEnvioBloqueado(em(-180), agora)).toBe(
      "Janela de 24 h fechada há 3h; o cliente precisa escrever ou use um template.",
    );
  });
  it("cliente que nunca escreveu", () => {
    expect(motivoDoEnvioBloqueado(undefined, agora)).toContain(
      "ainda não escreveu",
    );
  });
});

describe("duracaoCurta", () => {
  it("passa de um dia vira dias", () => {
    expect(duracaoCurta(49 * 60 * 60_000)).toBe("2 dias");
  });
});
