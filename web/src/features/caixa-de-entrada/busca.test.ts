import { describe, expect, it } from "vitest";

import { haFiltro, SEM_FILTROS, termoDeBusca, validarBusca } from "./busca";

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

  // spec 012, itens 1 e 6: sem ?aba, ?aba=precisa (link salvo) ou aba inválida cai na Fila
  it("sem aba, precisa ou aba inválida abre a Fila", () => {
    expect(validarBusca({}).aba).toBe("fila");
    expect(validarBusca({ aba: "precisa" }).aba).toBe("fila");
    expect(validarBusca({ aba: "fechadas" }).aba).toBe("fila");
    for (const aba of ["fila", "minhas", "automatico", "todas"]) {
      expect(validarBusca({ aba }).aba).toBe(aba);
    }
  });

  // spec 012, item 6 e Riscos: só a aba desconhecida avisa; "precisa" de link salvo fica calado
  it("aba desconhecida marca o aviso; sem aba, precisa ou aba válida não", () => {
    expect(validarBusca({ aba: "fechadas" }).abaInvalida).toBe(1);
    expect(validarBusca({ aba: 3 }).abaInvalida).toBe(1);
    expect(validarBusca({}).abaInvalida).toBeUndefined();
    expect(validarBusca({ aba: "precisa" }).abaInvalida).toBeUndefined();
    expect(validarBusca({ aba: "minhas" }).abaInvalida).toBeUndefined();
  });

  // spec 012, itens 11 e 17: etiquetas e modo voltam da URL ao recarregar
  it("etiquetas da URL: só textos válidos, sem repetidas, até 20", () => {
    const muitas = Array.from({ length: 25 }, (_, i) => `e${i}`);
    expect(
      validarBusca({ etiquetas: ["Urgente", " urgente", 3, "", "Família"] })
        .etiquetas,
    ).toEqual(["Urgente", "Família"]);
    expect(validarBusca({ etiquetas: muitas }).etiquetas).toHaveLength(20);
    expect(validarBusca({ etiquetas: "Urgente" }).etiquetas).toBeUndefined();
    expect(validarBusca({ etiquetas: [] }).etiquetas).toBeUndefined();
  });

  it("modo OU só com 'ou'; o E é o padrão e fica fora da URL", () => {
    expect(validarBusca({ modoEtiquetas: "ou" }).modoEtiquetas).toBe("ou");
    expect(validarBusca({ modoEtiquetas: "e" }).modoEtiquetas).toBeUndefined();
    expect(validarBusca({ modoEtiquetas: "x" }).modoEtiquetas).toBeUndefined();
  });

  it("número é texto; outro tipo vira sem filtro", () => {
    expect(validarBusca({ numero: "n-1" }).numero).toBe("n-1");
    expect(validarBusca({ numero: 12 }).numero).toBeUndefined();
  });

  // spec 012, item 16: auxiliar é tudo menos a aba
  it("número e etiquetas contam como filtro; a aba não", () => {
    expect(haFiltro({ aba: "minhas" })).toBe(false);
    expect(haFiltro({ aba: "fila", numero: "n-1" })).toBe(true);
    expect(haFiltro({ aba: "fila", etiquetas: ["Urgente"] })).toBe(true);
    expect(haFiltro({ aba: "fila", ...SEM_FILTROS })).toBe(false);
    expect(SEM_FILTROS).not.toHaveProperty("aba");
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

describe("consulta aberta na URL (spec 021)", () => {
  it("comConsulta=1 liga o filtro; outro valor fica ausente", () => {
    const ligado = validarBusca({ comConsulta: "1" });
    expect(ligado.comConsulta).toBe(1);
    expect(haFiltro(ligado)).toBe(true);
    expect(validarBusca({ comConsulta: "sim" }).comConsulta).toBeUndefined();
    expect(SEM_FILTROS).toHaveProperty("comConsulta", undefined);
  });
});

describe("agente na URL (spec 029, cenário 15)", () => {
  it("só uuid vale; outro texto vira sem filtro e o agente conta como filtro", () => {
    const id = "0199a1f0-0000-7000-8000-0000000000b1";
    expect(validarBusca({ agente: id }).agente).toBe(id);
    expect(validarBusca({ agente: "trabalhista" }).agente).toBeUndefined();
    expect(haFiltro({ aba: "fila", agente: id })).toBe(true);
    expect(SEM_FILTROS).toHaveProperty("agente", undefined);
  });
});
