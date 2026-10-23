import { describe, expect, it } from "vitest";

import { dataDaReuniao } from "./formatacao";

describe("dataDaReuniao", () => {
  it("mostra dia e hora no fuso de Brasília", () => {
    expect(dataDaReuniao("2026-10-30T17:00:00Z")).toBe("sex, 30/10 às 14h");
  });

  it("depois das 21h de Brasília não pula para o dia seguinte", () => {
    expect(dataDaReuniao("2026-10-30T01:30:00Z")).toBe("qui, 29/10 às 22h30");
  });
});
