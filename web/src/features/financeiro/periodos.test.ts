import { describe, expect, it } from "vitest";

import { inicioDoPeriodo, nomeDoPeriodo, proximoPeriodo } from "./periodos";

describe("períodos da meta", () => {
  it("acha o início do mês e da semana", () => {
    expect(inicioDoPeriodo("mensal", "2026-11-19")).toBe("2026-11-01");
    expect(inicioDoPeriodo("semanal", "2026-11-08")).toBe("2026-11-02");
  });
  it("anda para o próximo período, virando o ano", () => {
    expect(proximoPeriodo("mensal", "2026-12-15")).toBe("2027-01-01");
    expect(proximoPeriodo("semanal", "2026-11-05")).toBe("2026-11-09");
  });
  it("dá nome ao período", () => {
    expect(nomeDoPeriodo("mensal", "2026-11-01")).toBe("novembro de 2026");
    expect(nomeDoPeriodo("semanal", "2026-11-02")).toBe("semana de 02/11");
  });
});
