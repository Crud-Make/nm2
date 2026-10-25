import { describe, expect, it } from "vitest";

import { haFiltro, termoDeBusca, validarBusca } from "./busca";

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

describe("lead, cliente e paradas na URL", () => {
  it("tipo e parada válidos entram no filtro", () => {
    const filtros = validarBusca({ tipo: "cliente", parada: "1" });
    expect(filtros.tipo).toBe("cliente");
    expect(filtros.parada).toBe(1);
    expect(haFiltro(filtros)).toBe(true);
  });

  it("tipo e parada inválidos viram ausentes", () => {
    const filtros = validarBusca({ tipo: "todos", parada: "sim" });
    expect(filtros.tipo).toBeUndefined();
    expect(filtros.parada).toBeUndefined();
    expect(haFiltro(filtros)).toBe(false);
  });
});
