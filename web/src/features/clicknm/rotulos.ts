import type { Aviso, Prioridade, ResultadoLote, TipoEvento } from "./api/tipos";

export const ROTULO_DA_PRIORIDADE: Record<Prioridade, string> = {
  baixa: "Baixa",
  media: "Média",
  alta: "Alta",
  urgente: "Urgente",
};

export const ROTULO_DO_TIPO: Record<TipoEvento, string> = {
  tarefa: "Tarefa",
  ligacao: "Ligação",
  reuniao: "Reunião",
  compromisso: "Compromisso",
  audiencia: "Audiência",
};

export const PRIORIDADES: readonly Prioridade[] = ["baixa", "media", "alta", "urgente"];

export const TIPOS_DO_SISTEMA: readonly TipoEvento[] = [
  "tarefa",
  "ligacao",
  "reuniao",
  "compromisso",
  "audiencia",
];

// fechar avisa e não bloqueia (spec 055, itens 11 e 13)
export const TEXTO_DO_AVISO: Record<Aviso, string> = {
  subtarefas_abertas: "Fechada com subtarefa ainda aberta.",
  dependencia_aberta: "Fechada antes da tarefa pela qual ela espera.",
};

type ErroDoItem = NonNullable<ResultadoLote["itens"][number]["erro"]>;

export const TEXTO_DO_ERRO_DE_LOTE: Record<ErroDoItem, string> = {
  nao_encontrada: "não encontrada ou sem acesso",
  invalido: "o valor não vale para ela",
  conflito: "mudou enquanto isso; tente de novo",
};
