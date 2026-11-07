import type { Acao, Automacao, Condicao, Resultado } from "./api/automacoes";
import type { Escopo } from "./regra";

export const DIRECOES = {
  do_cliente: "do cliente",
  da_equipe: "da equipe",
  qualquer: "de qualquer lado",
} as const;

export const OPERADORES: Record<Condicao["operador"], string> = {
  e: "é",
  nao_e: "não é",
  contem: "contém",
  vazio: "está vazio",
  vencido: "está vencido",
  proximos_dias: "vence nos próximos dias",
};

// nas listas (etiquetas, responsáveis, tags), "é" é ter o item
const OPERADORES_DE_LISTA: Partial<Record<Condicao["operador"], string>> = {
  e: "inclui",
  nao_e: "não inclui",
};

export function rotuloDoOperador(campo: Condicao["campo"], op: Condicao["operador"]): string {
  if (campo === "etiquetas" && op === "e") return "tem a etiqueta";
  if (campo === "etiquetas" && op === "nao_e") return "não tem a etiqueta";
  if (campo === "responsavel" || campo === "tag") return OPERADORES_DE_LISTA[op] ?? OPERADORES[op];
  return OPERADORES[op];
}

export const APLICA_A: Record<NonNullable<Escopo["aplicaA"]>, string> = {
  tarefas: "Tarefas",
  subtarefas: "Subtarefas",
  ambas: "Tarefas e subtarefas",
};

// as listas fechadas do contrato (PrioridadeTarefa, GrupoStatus, TipoEvento)
export const PRIORIDADES: Record<NonNullable<Acao["prioridade"]>, string> = {
  urgente: "Urgente",
  alta: "Alta",
  media: "Média",
  baixa: "Baixa",
};

export const GRUPOS = {
  nao_iniciado: "Não iniciado",
  ativo: "Ativo",
  fechado: "Fechado",
} as const;

export const TIPOS = {
  tarefa: "Tarefa",
  ligacao: "Ligação",
  reuniao: "Reunião",
  compromisso: "Compromisso",
  audiencia: "Audiência",
} as const;

export const CRITERIOS: Record<NonNullable<Acao["criterio"]>, string> = {
  menos_carga: "Quem tem menos tarefas abertas",
  rodizio: "Rodízio",
};

export const MODOS: Record<NonNullable<Acao["modo"]>, string> = {
  adicionar: "Adicionar",
  remover: "Remover",
  substituir: "Substituir todos",
};

export const RESULTADOS: Record<Resultado, string> = {
  sucesso: "Sucesso",
  parcial: "Parcial",
  falhou: "Falhou",
  aguardando_horario: "Aguardando horário",
  pulada: "Pulada",
};

// pares [valor, rótulo] para o select, na ordem do registro
export const opcoesDe = <T extends string>(r: Record<T, string>) =>
  (Object.keys(r) as T[]).map((k) => [k, r[k]] as const);

export function prazo(horas: number): string {
  if (horas % 24 === 0) {
    const dias = horas / 24;
    return dias === 1 ? "1 dia" : `${dias} dias`;
  }
  return horas === 1 ? "1 hora" : `${horas} horas`;
}

export function descreverGatilho(
  r: Pick<Automacao, "gatilho" | "configGatilho">,
  rotulo: string,
): string {
  const c = r.configGatilho;
  if (r.gatilho === "sem_resposta" && c.horas !== undefined) {
    return `Sem resposta ${DIRECOES[c.direcao ?? "qualquer"]} há ${prazo(c.horas)}`;
  }
  return rotulo;
}

const formato = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

export const dataEHora = (iso: string) => formato.format(new Date(iso)).replace(",", "");
