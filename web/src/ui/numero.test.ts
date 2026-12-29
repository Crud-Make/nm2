import { describe, expect, it } from "vitest";

import { lerNumeroDigitado } from "./numero";

describe("lerNumeroDigitado", () => {
  it.each([
    ["1.500", 1500],
    ["1.500,50", 1500.5],
    ["1.234.567", 1234567],
    ["1500,5", 1500.5],
    ["1234.56", 1234.56],
    ["12.5", 12.5],
    ["0.500", 0.5],
    [" 0 ", 0],
    ["-3,5", -3.5],
  ])("%s", (texto, valor) => expect(lerNumeroDigitado(texto)).toBe(valor));

  it.each(["", "abc", "1,2,3", "1,500.00", "US$ 5"])("%s não é número", (texto) =>
    expect(lerNumeroDigitado(texto)).toBeUndefined(),
  );
});
