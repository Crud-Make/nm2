import { ehStatus } from "@/api/erro";

import type { EstadoImportacao, Fase, Motivo } from "../../api/importacoes";

export const FASES: readonly Fase[] = [
  "estrutura",
  "campos",
  "tarefas",
  "ligacoes",
  "comentarios",
  "tempo",
  "metas",
];

export const ROTULO_DA_FASE: Record<Fase, string> = {
  estrutura: "Espaços, pastas e listas",
  campos: "Campos e tags",
  tarefas: "Tarefas",
  ligacoes: "Dependências e relações",
  comentarios: "Comentários e anexos",
  tempo: "Tempo lançado",
  metas: "Metas",
  fim: "Terminando",
};

export const ROTULO_DO_ESTADO: Record<EstadoImportacao, string> = {
  na_fila: "Na fila",
  rodando: "Rodando",
  concluida: "Concluída",
  falhou: "Falhou",
};

export const TEXTO_DO_MOTIVO: Record<Motivo, string> = {
  token_invalido: "O ClickUp recusou o token. Cole um token novo para retomar.",
  clickup_fora: "O ClickUp ficou fora do ar e a importação parou. Retome em alguns minutos.",
  falha: "A importação parou por um erro. Retome para continuar de onde parou.",
};

const ROTULO_DO_ITEM: Record<string, string> = {
  espaco: "Espaços",
  pasta: "Pastas",
  lista: "Listas",
  status: "Status",
  campo: "Campos",
  opcao: "Opções de campo",
  tag: "Tags",
  tarefa: "Tarefas",
  checklist: "Checklists",
  item_checklist: "Itens de checklist",
  comentario: "Comentários",
  anexo: "Anexos",
  tipo_tarefa: "Tipos de tarefa",
};

export function rotuloDoItem(tipo: string): string {
  return ROTULO_DO_ITEM[tipo] ?? tipo;
}

export function contarEspacos(quantos: number): string {
  return `${quantos} ${quantos === 1 ? "espaço" : "espaços"}`;
}

// sem escolha gravada, a importação é do workspace inteiro
export function rotuloDosEspacos(ids: string[]): string {
  return ids.length === 0 ? "todos os espaços" : contarEspacos(ids.length);
}

// o token já passou na conferência: a recusa pode ser dele ou do que foi escolhido
export function erroDaEscolha(erro: Error | null, generico: string): string | undefined {
  if (erro === null) return undefined;
  if (ehStatus(erro, 422)) {
    return "O ClickUp recusou o token ou não mostra mais o que foi escolhido. Confira o token e escolha de novo.";
  }
  if (ehStatus(erro, 502)) return "O ClickUp não respondeu. Tente de novo em alguns minutos.";
  return generico;
}

// erro do token mostrado perto do campo
export function erroDoToken(erro: Error | null): string | undefined {
  if (erro === null) return undefined;
  if (ehStatus(erro, 422)) {
    return "O ClickUp recusou o token. Confira se copiou inteiro, começando por pk_.";
  }
  if (ehStatus(erro, 502)) return "O ClickUp não respondeu. Tente de novo em alguns minutos.";
  return "Não foi possível conferir o token. Confira a conexão e tente de novo.";
}
