import { describe, expect, it } from "vitest";

import { idDaProposta } from "./formatacao";

const ID = "0199a1f0-0000-7000-8000-0000000000a1";

describe("id da proposta na rota do aviso", () => {
  it("lê o id que o servidor põe em destino.rota", () => {
    expect(idDaProposta(`/caixa?proposta=${ID}`)).toBe(ID);
    expect(idDaProposta("/caixa")).toBeUndefined();
    expect(idDaProposta("/caixa?proposta=")).toBeUndefined();
    expect(idDaProposta(undefined)).toBeUndefined();
  });
});
