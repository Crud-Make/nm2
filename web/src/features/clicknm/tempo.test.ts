import { describe, expect, it } from "vitest";

import {
  formatarCorrendo,
  formatarDuracao,
  lerTags,
  rotuloDaSemana,
  rotuloDoDia,
  somarDias,
} from "./tempo";

describe("formatos do tempo", () => {
  it("duração no jeito que se digita", () => {
    expect(formatarDuracao(0)).toBe("0m");
    expect(formatarDuracao(45 * 60)).toBe("45m");
    expect(formatarDuracao(2 * 3600)).toBe("2h");
    expect(formatarDuracao(4500)).toBe("1h 15m");
  });

  it("cronômetro correndo em h:mm:ss", () => {
    expect(formatarCorrendo(249)).toBe("0:04:09");
    expect(formatarCorrendo(12 * 3600 + 30 * 60)).toBe("12:30:00");
    expect(formatarCorrendo(-3)).toBe("0:00:00");
  });

  it("tags por vírgula, sem repetidas e com limite", () => {
    expect(lerTags(" audiência, prazo,,prazo ")).toEqual({ tags: ["audiência", "prazo"] });
    expect(lerTags("").tags).toEqual([]);
    expect(lerTags("a,b,c,d,e,f,g,h,i,j,k").erro).toBe("Até 10 tags por lançamento.");
    expect(lerTags("x".repeat(41)).erro).toBe("Cada tag tem até 40 caracteres.");
  });

  it("semana: soma dias e rotula seg a dom", () => {
    expect(somarDias("2026-11-02", -7)).toBe("2026-10-26");
    expect(somarDias("2026-12-28", 7)).toBe("2027-01-04");
    expect(rotuloDoDia("2026-11-02")).toBe("seg 02/11");
    expect(rotuloDoDia("2026-11-08")).toBe("dom 08/11");
    expect(rotuloDaSemana(["2026-11-02", "2026-11-08"])).toBe("02/11 a 08/11/2026");
  });
});
