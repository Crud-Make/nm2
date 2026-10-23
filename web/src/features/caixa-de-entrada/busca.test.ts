import { describe, expect, it } from "vitest";

import { termoDeBusca, validarBusca } from "./busca";

describe("busca na URL", () => {
  it("menos de 2 letras não busca", () => {
    expect(termoDeBusca("a")).toBeUndefined();
    expect(termoDeBusca("  a ")).toBeUndefined();
    expect(termoDeBusca(" Ma ")).toBe("Ma");
  });

  it("o termo sobrevive à validação da URL e o inválido vira sem busca", () => {
    expect(validarBusca({ aba: "todas", busca: "maria" }).busca).toBe("maria");
    expect(validarBusca({ busca: "x" }).busca).toBeUndefined();
    expect(validarBusca({ busca: 12 }).busca).toBeUndefined();
  });
});
