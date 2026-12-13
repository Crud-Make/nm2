import { describe, expect, it } from "vitest";

import {
  ITENS_DO_MENU,
  ambienteDaTela,
  blocosVisiveis,
  itensDeConfiguracao,
} from "./catalogo-do-menu";

const resumo = (blocos: ReturnType<typeof blocosVisiveis>) =>
  blocos.map((bloco) => ({ nome: bloco.nome, itens: bloco.itens.map((item) => item.rotulo) }));

const AGENTES = ["Agente", "Conhecimento", "Conexões", "Templates"];

describe("blocos do menu", () => {
  it("no Jurídico mostra a caixa e as telas do Jurídico", () => {
    expect(resumo(blocosVisiveis("juridico", false))).toEqual([
      { nome: "Começo do dia", itens: ["Meu Painel", "Agenda", "Caixa de entrada", "Contatos"] },
      { nome: "Casos", itens: ["Controladoria", "Processos", "Audiências"] },
      { nome: "Trabalho técnico", itens: ["Produção Jurídica", "MinutoNM", "Cálculos"] },
      { nome: "Gestão", itens: ["ClickNM"] },
      { nome: "Agentes de IA", itens: AGENTES },
    ]);
  });

  it("no Empresarial a caixa fica e os setores jurídicos somem", () => {
    expect(resumo(blocosVisiveis("empresarial", false))).toEqual([
      { nome: "Começo do dia", itens: ["Meu Painel", "Agenda", "Caixa de entrada", "Contatos", "Chat"] },
      { nome: "Comercial", itens: ["Funil de Vendas", "Marketing e Vendas"] },
      { nome: "Gestão", itens: ["ClickNM", "Financeiro", "Business Intelligence", "Equipe"] },
      { nome: "Agentes de IA", itens: AGENTES },
    ]);
  });

  it("guarda escondido o que ainda não tem tela", () => {
    const escondidos = ITENS_DO_MENU.filter((item) => !item.tela).map((item) => item.rotulo);
    expect(escondidos).toEqual([]);
  });

  it("Chaves fica nas configurações e só para o dono; respostas rápidas para todos", () => {
    expect(itensDeConfiguracao(false).map((item) => item.rotulo)).toEqual([
      "Geral",
      "Respostas rápidas",
      "Custos",
      "Listas",
    ]);
    expect(itensDeConfiguracao(true).map((item) => item.rotulo)).toEqual([
      "Geral",
      "Respostas rápidas",
      "Custos",
      "Listas",
      "Chaves",
    ]);
  });

  it("uma tela jurídica puxa o ambiente; a caixa e as configurações não", () => {
    expect(ambienteDaTela("/chat")).toBe("empresarial");
    expect(ambienteDaTela("/marketing")).toBe("empresarial");
    expect(ambienteDaTela("/processos")).toBe("juridico");
    expect(ambienteDaTela("/minutonm/peca")).toBe("juridico");
    expect(ambienteDaTela("/funil-vendas")).toBe("empresarial");
    expect(ambienteDaTela("/equipe")).toBe("empresarial");
    expect(ambienteDaTela("/financeiro")).toBe("empresarial");
    expect(ambienteDaTela("/dashboard")).toBeNull();
    expect(ambienteDaTela("/caixa")).toBeNull();
    expect(ambienteDaTela("/agente")).toBeNull();
    expect(ambienteDaTela("/clicknm/listas/x")).toBeNull();
  });
});
