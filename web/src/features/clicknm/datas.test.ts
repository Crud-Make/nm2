import { describe, expect, it } from "vitest";

import { doCampo, formatarData, paraCampo } from "./datas";

describe("datas no fuso do escritório", () => {
  it("lê o ISO no horário de São Paulo, com e sem hora", () => {
    expect(paraCampo("2026-11-06T17:30:00Z", true)).toBe("2026-11-06T14:30");
    expect(paraCampo("2026-11-07T01:00:00Z", false)).toBe("2026-11-06");
    expect(paraCampo(undefined, true)).toBe("");
  });

  it("grava com o deslocamento -03:00; vazio tira a data", () => {
    expect(doCampo("2026-11-06T14:30", true)).toBe("2026-11-06T14:30:00-03:00");
    expect(doCampo("2026-11-06", false)).toBe("2026-11-06T00:00:00-03:00");
    expect(doCampo("", true)).toBeNull();
  });

  it("mostra dd/mm/aaaa e hh:mm", () => {
    expect(formatarData("2026-11-06T17:30:00Z", true)).toBe("06/11/2026, 14:30");
    expect(formatarData("2026-11-06T17:30:00Z", false)).toBe("06/11/2026");
  });
});
