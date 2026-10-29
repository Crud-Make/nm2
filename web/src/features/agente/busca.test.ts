import { describe, expect, it } from "vitest";

import { validarBuscaDoAgente } from "./busca";

const conversa = "c0000000-0000-4000-8000-000000000001";

describe("validarBuscaDoAgente", () => {
  it("sem aba ou aba desconhecida cai na Configuração, sem filtro", () => {
    expect(validarBuscaDoAgente({})).toEqual({});
    expect(validarBuscaDoAgente({ aba: "outra", conversa })).toEqual({});
  });

  it("o agente criado aberto vem da URL nas duas abas", () => {
    expect(validarBuscaDoAgente({ agente: conversa })).toEqual({ agente: conversa });
    expect(validarBuscaDoAgente({ agente: "atendimento" })).toEqual({});
    expect(validarBuscaDoAgente({ aba: "atendimentos", agente: conversa })).toEqual({
      aba: "atendimentos",
      agente: conversa,
    });
  });

  it("o link da caixa abre a lista daquela conversa", () => {
    expect(validarBuscaDoAgente({ aba: "atendimentos", conversa })).toEqual({
      aba: "atendimentos",
      conversa,
    });
  });

  it("resultado e id fora do contrato somem em vez de virar 400", () => {
    const busca = validarBuscaDoAgente({
      aba: "atendimentos",
      resultado: "em_andamento",
      conversa: "nao-e-uuid",
      atendimento: 42,
    });
    expect(busca).toEqual({ aba: "atendimentos" });
    expect(validarBuscaDoAgente({ aba: "atendimentos", resultado: "passou" }).resultado).toBe(
      "passou",
    );
  });
});
