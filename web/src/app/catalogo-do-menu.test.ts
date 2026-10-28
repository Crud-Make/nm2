import { describe, expect, it } from "vitest";

import { GRUPOS_DO_MENU, gruposVisiveis, type GrupoDoMenu } from "./catalogo-do-menu";

const resumo = (grupos: readonly GrupoDoMenu[]) =>
  grupos.map((grupo) => ({ titulo: grupo.titulo, itens: grupo.itens.map((item) => item.rotulo) }));

describe("gruposVisiveis", () => {
  it("mostra só os grupos com tela pronta, na ordem da spec", () => {
    expect(resumo(gruposVisiveis(false))).toEqual([
      { titulo: "Atendimento", itens: ["Caixa de entrada"] },
      { titulo: "Jurídico", itens: ["Processos", "MinutoNM"] },
      { titulo: "Agentes de IA", itens: ["Agente", "Conhecimento"] },
      { titulo: "Canais", itens: ["Conexões", "Templates"] },
    ]);
  });

  it("o catálogo guarda os quatro grupos e a Agenda sem tela", () => {
    expect(GRUPOS_DO_MENU.map((grupo) => grupo.id)).toEqual([
      "atendimento",
      "crm",
      "juridico",
      "agentes",
      "canais",
      "plataforma",
    ]);
    const agenda = GRUPOS_DO_MENU[0]?.itens.find((item) => item.id === "agenda");
    expect(agenda?.tela).toBe(false);
  });

  it("grupo entra sozinho quando um item dele ganha tela", () => {
    const [atendimento] = GRUPOS_DO_MENU;
    if (!atendimento) throw new Error("catálogo sem Atendimento");
    const crm: GrupoDoMenu = {
      id: "crm",
      titulo: "CRM",
      itens: atendimento.itens.map((item) => ({ ...item, tela: item.id === "agenda" })),
    };
    expect(resumo(gruposVisiveis(false, [crm, ...GRUPOS_DO_MENU.slice(1)]))).toEqual([
      { titulo: "CRM", itens: ["Agenda"] },
      { titulo: "Jurídico", itens: ["Processos", "MinutoNM"] },
      { titulo: "Agentes de IA", itens: ["Agente", "Conhecimento"] },
      { titulo: "Canais", itens: ["Conexões", "Templates"] },
    ]);
  });

  it("Chaves só aparece para o dono da plataforma", () => {
    expect(resumo(gruposVisiveis(true)).at(-1)).toEqual({
      titulo: "Plataforma",
      itens: ["Chaves"],
    });
    expect(resumo(gruposVisiveis(false)).some((g) => g.titulo === "Plataforma")).toBe(false);
  });
});
