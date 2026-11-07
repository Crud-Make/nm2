import type { components } from "@/api/esquema";

import type { Acao, Automacao, Condicao, EntradaAutomacao, Gatilho } from "./api/automacoes";
import { camposDoNo, condicaoDoNo, type Catalogo } from "./api/catalogo";

export type Alvo = "conversa" | "tarefa";
export type Escopo = components["schemas"]["EscopoAutomacao"];

// spec 055-E0: as condições somam as dos grupos
export const LIMITES: Record<Alvo, { condicoes: number; acoes: number }> = {
  conversa: { condicoes: 10, acoes: 10 },
  tarefa: { condicoes: 15, acoes: 6 },
};

const GATILHO_INICIAL: Record<Alvo, Gatilho> = {
  conversa: "lead.recebido",
  tarefa: "tarefa.criada",
};

// um item da lista de condições: a condição simples ou o grupo "ou". O grupo guarda a forma em que veio, para a
// regra salva sem mudança voltar igual
export interface ItemDoRascunho {
  grupo: boolean;
  condicoes: Condicao[];
}

// o editor guarda o prazo em horas ou dias; o contrato só conhece horas
export interface Rascunho extends Omit<EntradaAutomacao, "condicoes" | "escopo"> {
  alvo: Alvo;
  escopo: Escopo;
  itens: ItemDoRascunho[];
  quantidade: number;
  unidade: "horas" | "dias";
}

export function rascunhoDe(r?: Automacao, alvoNovo: Alvo = "conversa"): Rascunho {
  const alvo = r?.alvoTipo ?? alvoNovo;
  const horas = r?.configGatilho?.horas ?? 48;
  const emDias = horas % 24 === 0;
  return {
    alvo,
    nome: r?.nome ?? "",
    gatilho: r?.gatilho ?? GATILHO_INICIAL[alvo],
    configGatilho: r?.configGatilho ?? {},
    escopo: r?.escopo ?? { aplicaA: "tarefas" },
    itens: (r?.condicoes ?? []).map((c) =>
      "ou" in c ? { grupo: true, condicoes: c.ou } : { grupo: false, condicoes: [c] },
    ),
    acoes: r?.acoes ?? [],
    quantidade: emDias ? horas / 24 : horas,
    unidade: emDias ? "dias" : "horas",
  };
}

// trocar o alvo recomeça gatilho, condições e ações: as de um alvo não valem no outro
export const comAlvo = (r: Rascunho, alvo: Alvo, gatilho: Gatilho): Rascunho => ({
  ...rascunhoDe(undefined, alvo),
  nome: r.nome,
  gatilho,
});

// trocar o nó apaga o status e a tag já escolhidos: eram do nó antigo e a pessoa escolhe de novo
export function comEscopo(r: Rascunho, escopo: Escopo, c: Catalogo): Partial<Rascunho> {
  if (escopo.noTipo === r.escopo.noTipo && escopo.noId === r.escopo.noId) return { escopo };
  const itens = r.itens.map((i) => ({
    ...i,
    condicoes: i.condicoes.map((x) => (condicaoDoNo(c, x.campo) ? { ...x, valor: "" } : x)),
  }));
  const acoes = r.acoes.map((a) => {
    const limpa = { ...a };
    for (const nome of camposDoNo(c, a.tipo)) Reflect.deleteProperty(limpa, nome);
    return limpa;
  });
  return { escopo, itens, acoes };
}

export const contarCondicoes = (itens: ItemDoRascunho[]) =>
  itens.reduce((n, i) => n + i.condicoes.length, 0);

function condicoesDe(itens: ItemDoRascunho[]): EntradaAutomacao["condicoes"] {
  return itens.flatMap((i): EntradaAutomacao["condicoes"] => {
    const [primeira] = i.condicoes;
    if (primeira === undefined) return [];
    return i.grupo ? [{ ou: i.condicoes }] : [primeira];
  });
}

// o escopo leva só o que foi escolhido; sem fontes, o servidor aplica o padrão do catálogo
function escopoDe(e: Escopo): Escopo {
  return {
    ...(e.noTipo === undefined ? {} : { noTipo: e.noTipo, noId: e.noId }),
    aplicaA: e.aplicaA ?? "tarefas",
    ...(e.fontes === undefined ? {} : { fontes: e.fontes }),
  };
}

export function entradaDe(r: Rascunho): EntradaAutomacao {
  const base = {
    nome: r.nome.trim(),
    gatilho: r.gatilho,
    condicoes: condicoesDe(r.itens),
    acoes: r.acoes,
  };
  if (r.alvo === "tarefa") return { ...base, configGatilho: {}, escopo: escopoDe(r.escopo) };
  if (r.gatilho === "sem_resposta") {
    const horas = r.unidade === "dias" ? r.quantidade * 24 : r.quantidade;
    return { ...base, configGatilho: { horas, direcao: r.configGatilho?.direcao ?? "do_cliente" } };
  }
  if (r.gatilho === "lead.recebido" && r.configGatilho?.fonteId !== undefined) {
    return { ...base, configGatilho: { fonteId: r.configGatilho.fonteId } };
  }
  return { ...base, configGatilho: {} };
}

export const novaCondicao = (
  campo: Condicao["campo"],
  operador: Condicao["operador"],
): Condicao => ({ campo, operador, valor: "" });

export const novaAcao = (tipo: Acao["tipo"]): Acao => ({ tipo });
