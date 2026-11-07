import type { ColunaDoQuadro, Soltura } from "@/ui/quadro/quadro";

import type { MovimentoDaTarefa } from "../../api/visualizacoes";
import type { Prioridade, TarefaNaLista } from "../../api/tipos";
import { posicaoAoSoltar } from "../../regras";
import { PRIORIDADES, ROTULO_DA_PRIORIDADE } from "../../rotulos";

export type Agrupamento =
  | "status"
  | "responsavel"
  | "prioridade"
  | "tag"
  | "prazo"
  | "campo"
  | "nenhum";

export type Acao =
  | { tipo: "status"; movimento: MovimentoDaTarefa }
  | { tipo: "prioridade"; tarefaId: string; prioridade: Prioridade };

// a mudança que o cartão sofre na tela antes da resposta (otimista)
export interface Deslocamento {
  id: string;
  tarefaId: string;
  de: string;
  para: string;
  antesDeId?: string;
  mudar: Partial<TarefaNaLista>;
}

const ROTULO_DO_PRAZO: Record<string, string> = {
  atrasada: "Atrasada",
  hoje: "Hoje",
  esta_semana: "Esta semana",
  depois: "Depois",
  sem_prazo: "Sem prazo",
};

// o back manda o rótulo vazio quando a tela traduz (prioridade e prazo)
export function rotuloDoGrupo(agrupamento: Agrupamento, chave: string, rotulo: string): string {
  if (rotulo !== "") return rotulo;
  if (agrupamento === "prioridade" && ehPrioridade(chave)) return ROTULO_DA_PRIORIDADE[chave];
  if (agrupamento === "prazo") return ROTULO_DO_PRAZO[chave] ?? chave;
  if (chave === "todas") return "Todas as tarefas";
  return "Sem valor";
}

function ehPrioridade(chave: string): chave is Prioridade {
  return PRIORIDADES.some((p) => p === chave);
}

export function podeArrastar(agrupamento: Agrupamento) {
  return agrupamento === "status" || agrupamento === "prioridade";
}

type Colunas = readonly ColunaDaTarefa[];

function idsDa(colunas: Colunas, colunaId: string) {
  return colunas.find((c) => c.id === colunaId)?.itens.map((t) => t.id) ?? [];
}

// status: entre colunas e dentro (ordem manual); prioridade: só entre colunas
export function acaoDoSoltar(
  agrupamento: Agrupamento,
  soltura: Soltura,
  colunas: Colunas,
  ordemManual: boolean,
): { acao: Acao; deslocamento: Deslocamento } | undefined {
  const { itemId, deColunaId, paraColunaId, sobreId } = soltura;
  const mesma = deColunaId === paraColunaId;
  const base = { id: crypto.randomUUID(), tarefaId: itemId, de: deColunaId, para: paraColunaId };
  if (agrupamento === "prioridade") {
    if (mesma || !ehPrioridade(paraColunaId)) return undefined;
    const prioridade = paraColunaId;
    return {
      acao: { tipo: "prioridade", tarefaId: itemId, prioridade },
      deslocamento: { ...base, mudar: { prioridade } },
    };
  }
  if (agrupamento !== "status") return undefined;
  const alvo = ordemManual && sobreId !== undefined && sobreId !== itemId ? sobreId : undefined;
  if (mesma && alvo === undefined) return undefined;
  const lugar =
    alvo === undefined ? undefined : posicaoAoSoltar(idsDa(colunas, paraColunaId), itemId, alvo);
  if (alvo !== undefined && lugar === undefined) return undefined;
  return {
    acao: {
      tipo: "status",
      movimento: { tarefaId: itemId, statusId: paraColunaId, posicao: lugar?.posicao },
    },
    deslocamento: { ...base, antesDeId: alvo, mudar: { statusId: paraColunaId } },
  };
}

function inserir(tarefas: readonly TarefaNaLista[], tarefa: TarefaNaLista, antesDeId?: string) {
  const indice = antesDeId === undefined ? -1 : tarefas.findIndex((t) => t.id === antesDeId);
  if (indice < 0) return [...tarefas, tarefa];
  return [...tarefas.slice(0, indice), tarefa, ...tarefas.slice(indice)];
}

export interface ColunaDaTarefa extends ColunaDoQuadro<TarefaNaLista> {
  total: number;
  limite?: number;
  cor?: string;
}

// otimista: o cartão aparece no destino até a resposta e a releitura chegarem
export function deslocar(colunas: readonly ColunaDaTarefa[], d: Deslocamento): ColunaDaTarefa[] {
  const movida = colunas.flatMap((c) => c.itens).find((t) => t.id === d.tarefaId);
  if (movida === undefined) return [...colunas];
  // a releitura pode chegar antes de o deslocamento sair: aí ele já está no destino
  const naOrigem = colunas.find((c) => c.id === d.de)?.itens.some((t) => t.id === d.tarefaId);
  const mudou = d.de !== d.para && naOrigem === true;
  return colunas.map((coluna) => {
    let itens = coluna.itens.filter((t) => t.id !== d.tarefaId);
    let total = coluna.total;
    if (coluna.id === d.de && mudou) total -= 1;
    if (coluna.id === d.para) {
      itens = inserir(itens, { ...movida, ...d.mudar }, d.antesDeId);
      if (mudou) total += 1;
    }
    return { ...coluna, itens, total };
  });
}
