import { describe, expect, it } from "vitest";

import {
  ITENS_DO_MENU,
  ambienteDaTela,
  blocosVisiveis,
  itensDeConfiguracao,
} from "./catalogo-do-menu";

const resumo = (blocos: ReturnType<typeof blocosVisiveis>) =>
  blocos.map((bloco) => ({ nome: bloco.nome, itens: bloco.itens.map((item) => item.rotulo) }));

describe("blocos do menu", () => {
  it("no Jurídico mostra a caixa, os processos e o MinutoNM", () => {
    expect(resumo(blocosVisiveis("juridico", false))).toEqual([
      { nome: "Começo do dia", itens: ["Caixa de entrada"] },
      { nome: "Casos", itens: ["Processos"] },
      { nome: "Trabalho técnico", itens: ["MinutoNM"] },
    ]);
  });

  it("no Empresarial a caixa fica e os setores jurídicos somem", () => {
    expect(resumo(blocosVisiveis("empresarial", false))).toEqual([
      { nome: "Começo do dia", itens: ["Caixa de entrada"] },
    ]);
  });

  it("guarda escondido o que ainda não tem tela", () => {
    const escondidos = ITENS_DO_MENU.filter((item) => !item.tela).map((item) => item.rotulo);
    expect(escondidos).toEqual([
      "Meu Painel",
      "Agenda",
      "Chat",
      "Controladoria",
      "Audiências",
      "Produção Jurídica",
      "Cálculos",
      "Funil de Vendas",
      "Marketing e Vendas",
      "Financeiro",
      "Business Intelligence",
      "Equipe",
    ]);
  });

  it("Chaves fica nas configurações e só para o dono", () => {
    expect(itensDeConfiguracao(false).map((item) => item.rotulo)).toEqual([
      "Agente",
      "Conhecimento",
      "Conexões",
      "Templates",
    ]);
    expect(itensDeConfiguracao(true).map((item) => item.rotulo)).toContain("Chaves");
  });

  it("uma tela jurídica puxa o ambiente; a caixa e as configurações não", () => {
    expect(ambienteDaTela("/processos")).toBe("juridico");
    expect(ambienteDaTela("/minutonm/peca")).toBe("juridico");
    expect(ambienteDaTela("/caixa")).toBeNull();
    expect(ambienteDaTela("/agente")).toBeNull();
  });
});
