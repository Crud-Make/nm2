import { describe, expect, it } from "vitest";

import { formatarPercentual, formatarSegundos, SEM_DADO } from "./formatacao";

describe("formatarSegundos", () => {
  it("sem dado: mostra 'sem dado', nunca 0 s (spec 052, cenário 4)", () => {
    expect(formatarSegundos(undefined)).toBe(SEM_DADO);
  });

  it("menos de um minuto: só segundos, arredondado", () => {
    expect(formatarSegundos(42)).toBe("42 s");
    expect(formatarSegundos(42.4)).toBe("42 s");
    expect(formatarSegundos(42.6)).toBe("43 s");
    expect(formatarSegundos(0)).toBe("0 s");
  });

  it("minuto exato: sem os segundos", () => {
    expect(formatarSegundos(60)).toBe("1 min");
    expect(formatarSegundos(120)).toBe("2 min");
  });

  it("minutos e segundos juntos", () => {
    expect(formatarSegundos(90)).toBe("1 min 30 s");
    expect(formatarSegundos(125)).toBe("2 min 5 s");
  });

  it("minutos com milhar: usa o separador pt-BR", () => {
    expect(formatarSegundos(60_000)).toBe("1.000 min");
  });
});

describe("formatarPercentual", () => {
  it("sem dado: mostra 'sem dado', nunca 0% (spec 052, cenário 4)", () => {
    expect(formatarPercentual(undefined)).toBe(SEM_DADO);
  });

  it("arredonda para o inteiro mais próximo", () => {
    expect(formatarPercentual(75)).toBe("75%");
    expect(formatarPercentual(74.4)).toBe("74%");
    expect(formatarPercentual(74.5)).toBe("75%");
    expect(formatarPercentual(0)).toBe("0%");
    expect(formatarPercentual(100)).toBe("100%");
  });
});
