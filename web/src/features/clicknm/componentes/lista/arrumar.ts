import type { Prioridade, TarefaNaLista } from "../../api/tipos";
import type {
  ColunaVisualizacao,
  ConfigVisualizacao,
  GrupoConsulta,
} from "../../api/visualizacoes";
import { ROTULO_DA_PRIORIDADE } from "../../rotulos";

export interface LinhaArrumada {
  tarefa: TarefaNaLista;
  nivel: number;
}

// expandidas: a subtarefa vem logo abaixo da pai (quando a pai está no grupo); nos outros modos, na ordem do servidor
export function arrumarSubtarefas(
  tarefas: readonly TarefaNaLista[],
  modo: ConfigVisualizacao["subtarefas"],
): LinhaArrumada[] {
  if (modo !== "expandidas") return tarefas.map((tarefa) => ({ tarefa, nivel: 0 }));
  const ids = new Set(tarefas.map((t) => t.id));
  const filhas = new Map<string, TarefaNaLista[]>();
  for (const t of tarefas) {
    if (t.tarefaPaiId === undefined || !ids.has(t.tarefaPaiId)) continue;
    filhas.set(t.tarefaPaiId, [...(filhas.get(t.tarefaPaiId) ?? []), t]);
  }
  const saida: LinhaArrumada[] = [];
  const por = (t: TarefaNaLista, nivel: number) => {
    saida.push({ tarefa: t, nivel });
    for (const f of filhas.get(t.id) ?? []) por(f, nivel + 1);
  };
  for (const t of tarefas) {
    if (t.tarefaPaiId === undefined || !ids.has(t.tarefaPaiId)) por(t, 0);
  }
  return saida;
}

const FAIXAS_DO_PRAZO: Record<string, string> = {
  atrasada: "Atrasadas",
  hoje: "Hoje",
  esta_semana: "Esta semana",
  depois: "Depois",
  sem_prazo: "Sem prazo",
};

const ehPrioridade = (c: string): c is Prioridade => c in ROTULO_DA_PRIORIDADE;

// o servidor manda o rótulo vazio quando a tela traduz (prioridade e prazo)
export function rotuloDoGrupo(g: GrupoConsulta): string {
  if (g.rotulo !== "") return g.rotulo;
  if (ehPrioridade(g.chave)) return ROTULO_DA_PRIORIDADE[g.chave];
  if (g.chave === "todas") return "Todas as tarefas";
  if (g.chave === "vazio") return "Sem valor";
  return FAIXAS_DO_PRAZO[g.chave] ?? g.chave;
}

export const LARGURA_DO_NOME = 320;
const LARGURA_PADRAO = 140;

export interface ColunaPosta {
  coluna: ColunaVisualizacao;
  largura: number;
  // distância da esquerda quando a coluna é fixa (presa ao rolar para o lado)
  esquerda?: number;
}

// as fixas vêm logo depois do nome, presas; as outras rolam
export function porColunas(colunas: readonly ColunaVisualizacao[]): ColunaPosta[] {
  let esquerda = LARGURA_DO_NOME;
  const fixas = colunas
    .filter((c) => c.fixa === true)
    .map((coluna) => {
      const largura = coluna.largura ?? LARGURA_PADRAO;
      const posta = { coluna, largura, esquerda };
      esquerda += largura;
      return posta;
    });
  const soltas = colunas
    .filter((c) => c.fixa !== true)
    .map((coluna) => ({ coluna, largura: coluna.largura ?? LARGURA_PADRAO }));
  return [...fixas, ...soltas];
}
