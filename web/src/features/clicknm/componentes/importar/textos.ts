import { ehStatus } from "@/api/erro";

import type { Bloqueio, Fase, Importacao, Motivo } from "../../api/importacoes";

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
  previa: "Contando o que entra…",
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

const ROTULO_DO_ESTADO: Record<Importacao["estado"], string> = {
  na_fila: "Na fila",
  rodando: "Importando",
  aguardando: "Aguardando confirmação",
  concluida: "Concluída",
  falhou: "Falhou",
};

export function rotuloDoEstado(i: Pick<Importacao, "estado" | "progresso">): string {
  if (i.estado === "rodando" && i.progresso.fase === "previa") return "Contando";
  return ROTULO_DO_ESTADO[i.estado];
}

export const TEXTO_DO_MOTIVO: Record<Motivo, string> = {
  token_invalido:
    "O ClickUp recusou o token cadastrado. O administrador precisa trocá-lo no topo desta tela; depois, retome.",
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
  valor: "Valores de campo",
  tag: "Tags",
  tarefa: "Tarefas",
  outra_lista: "Em mais de uma lista",
  subtarefa: "Subtarefas",
  pai: "Tarefa principal",
  dependencia: "Dependências",
  ligacao: "Ligações entre tarefas",
  descricao: "Descrições",
  checklist: "Checklists",
  item_checklist: "Itens de checklist",
  comentario: "Comentários",
  anexo: "Anexos",
  tipo_tarefa: "Tipos de tarefa",
  doc: "Docs",
  pagina_doc: "Páginas de Doc",
  meta: "Metas",
  meta_pasta: "Pastas de metas",
  meta_alvo: "Alvos de metas",
  tempo: "Tempo lançado",
  historico: "Mudanças de status",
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

export function contar(quantos: number, um: string, varios: string): string {
  return `${quantos.toLocaleString("pt-BR")} ${quantos === 1 ? um : varios}`;
}

// o que bloqueia para sempre vem antes do que espera alguém decidir
export const MOTIVOS_DO_BLOQUEIO: readonly {
  motivo: Bloqueio["motivo"];
  titulo: string;
  explica: string;
}[] = [
  {
    motivo: "privado",
    titulo: "Bloqueados: privados no ClickUp",
    explica:
      "Não entram, nem o que está dentro. No NM só o espaço inteiro pode ser fechado, e quem está nele passaria a ver.",
  },
  {
    motivo: "gestor_sem_acesso",
    titulo: "Bloqueados: espaço privado com gestor sem acesso",
    explica:
      "Gestores e administradores veem todos os espaços do NM. Para entrar, todos precisam ser membros do espaço no ClickUp.",
  },
  {
    motivo: "anexo_grande",
    titulo: "Bloqueados: anexos acima de 100 MB",
    explica: "A tarefa entra sem o arquivo, que continua no ClickUp.",
  },
  {
    motivo: "nao_verificado",
    titulo: "Pendentes: o ClickUp não disse se é privado",
    explica: "Na dúvida, não entram. Confira se o dono do token tem acesso a eles e conte de novo.",
  },
  {
    motivo: "ficou_privado",
    titulo: "Pendentes: já estão no NM e ficaram privados no ClickUp",
    explica: "Não são mais atualizados aqui. Decida se continuam no NM.",
  },
];

export const NOME_DO_BLOQUEADO: Record<Bloqueio["tipo"], string> = {
  espaco: "Espaço",
  pasta: "Pasta",
  lista: "Lista",
  tarefa: "Tarefa",
  anexo: "Anexo",
  doc: "Doc",
};

const CLICKUP_FORA =
  "O ClickUp não respondeu. Tente de novo em alguns minutos; se continuar, troque o token no topo desta tela.";

// erro de quem usa o token cadastrado: ler workspaces e espaços, contar, confirmar
export function erroDoCadastrado(erro: Error | null, generico: string): string | undefined {
  if (erro === null) return undefined;
  if (ehStatus(erro, 409)) return "Já há uma importação rodando neste escritório.";
  if (ehStatus(erro, 422)) {
    return "O ClickUp recusou o token cadastrado ou não mostra mais o que foi escolhido. O administrador precisa trocar o token no topo desta tela.";
  }
  if (ehStatus(erro, 502)) return CLICKUP_FORA;
  return generico;
}

// erro ao cadastrar, mostrado perto do campo
export function erroDoToken(erro: Error | null): string | undefined {
  if (erro === null) return undefined;
  if (ehStatus(erro, 422)) {
    return "O ClickUp recusou o token. Confira se copiou inteiro, começando por pk_, ou gere outro.";
  }
  if (ehStatus(erro, 502))
    return "O ClickUp não respondeu e o token não foi guardado. Tente de novo em alguns minutos.";
  return "Não foi possível guardar o token. Confira a conexão e tente de novo.";
}
