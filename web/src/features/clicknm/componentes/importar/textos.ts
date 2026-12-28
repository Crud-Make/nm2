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
  "vinculos",
  "docs",
];

export const ROTULO_DA_FASE: Record<Fase, string> = {
  estrutura: "Espaços, pastas e listas",
  campos: "Campos e tags",
  tarefas: "Tarefas",
  ligacoes: "Dependências e relações",
  comentarios: "Comentários e anexos",
  tempo: "Tempo lançado",
  metas: "Metas",
  vinculos: "Ligar às pastas dos clientes",
  docs: "Docs do ClickUp",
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
  doc: "Docs",
  pagina_doc: "Páginas de Doc",
};

export function rotuloDoItem(tipo: string): string {
  return ROTULO_DO_ITEM[tipo] ?? tipo;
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
