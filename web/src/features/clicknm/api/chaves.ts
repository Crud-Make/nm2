import type { components } from "@/api/esquema";

import type { DonoTipo } from "./tipos";

type DonoVisualizacao = components["schemas"]["DonoVisualizacao"];
type ConfigVisualizacao = components["schemas"]["ConfigVisualizacao"];

// tudo sob ["clicknm"]: o aviso clicknm.mudou.v1 do tempo real invalida esse prefixo
export const chaves = {
  raiz: ["clicknm"] as const,
  arvore: ["clicknm", "arvore"] as const,
  modelos: ["clicknm", "modelos"] as const,
  equipe: ["clicknm", "equipe"] as const,
  tarefas: (listaId: string) => ["clicknm", "tarefas", listaId] as const,
  tarefa: (id: string) => ["clicknm", "tarefa", id] as const,
  cronometro: ["clicknm", "cronometro"] as const,
  tempo: (tarefaId: string) => ["clicknm", "tempo", tarefaId] as const,
  folha: (filtro: { usuarioId?: string; semana?: string }) => ["clicknm", "folha", filtro] as const,
  pastasDeMetas: ["clicknm", "metas", "pastas"] as const,
  metas: (filtro: { pastaId?: string; semPasta?: boolean; arquivadas?: boolean }) =>
    ["clicknm", "metas", "lista", filtro] as const,
  meta: (id: string) => ["clicknm", "metas", "meta", id] as const,
  funcoes: (donoTipo: DonoTipo, id: string) => ["clicknm", "funcoes", donoTipo, id] as const,
  modelosEstrutura: (tipo: DonoTipo) => ["clicknm", "modelos-estrutura", tipo] as const,
  lixeira: ["clicknm", "lixeira"] as const,
  status: (donoTipo: DonoTipo, id: string) => ["clicknm", "status", donoTipo, id] as const,
  tags: (espacoId: string) => ["clicknm", "tags", espacoId] as const,
  tiposTarefa: ["clicknm", "tipos-tarefa"] as const,
  campos: ["clicknm", "campos"] as const,
  camposDaLista: (listaId: string) => ["clicknm", "campos-da-lista", listaId] as const,
  formularios: (listaId: string) => ["clicknm", "formularios", listaId] as const,
  visualizacoes: (dono: DonoVisualizacao) => ["clicknm", "visualizacoes", dono] as const,
  visualizacao: (id: string) => ["clicknm", "visualizacao", id] as const,
  consulta: (dono: DonoVisualizacao, config: ConfigVisualizacao) =>
    ["clicknm", "consulta", dono, config] as const,
  card: (consulta: unknown) => ["clicknm", "card", consulta] as const,
  resumo: (visId: string) => ["clicknm", "resumo", visId] as const,
  comentariosDoPainel: (visId: string) => ["clicknm", "comentarios-painel", visId] as const,
  sprints: (pastaId: string) => ["clicknm", "sprints", pastaId] as const,
};
