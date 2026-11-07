import type { Acao, Automacao, Condicao, Gatilho, Resultado } from "./api/automacoes";

export const GATILHOS: Record<Gatilho, string> = {
  "lead.recebido": "Lead novo",
  "mensagem.recebida": "Mensagem recebida",
  "reuniao.marcada": "Reunião marcada",
  "reuniao.desmarcada": "Reunião desmarcada",
  sem_resposta: "Sem resposta",
  "tarefa.criada": "Tarefa criada",
  "tarefa.status_mudou": "Status mudou",
  "tarefa.atualizada": "Tarefa alterada",
  "tarefa.atribuida": "Responsável adicionado",
  "tarefa.comentada": "Comentário adicionado",
  "tarefa.desbloqueada": "Tarefa desbloqueada",
  "tarefa.movida": "Entrou na lista",
  "tarefa.concluida": "Tarefa concluída",
};

export const DIRECOES = {
  do_cliente: "do cliente",
  da_equipe: "da equipe",
  qualquer: "de qualquer lado",
} as const;

export const CAMPOS: Record<Condicao["campo"], string> = {
  canal: "Canal",
  origem: "Origem",
  etiquetas: "Etiquetas",
  texto_mensagem: "Texto da mensagem",
  status: "Status",
  grupo: "Grupo do status",
  prioridade: "Prioridade",
  responsavel: "Responsável",
  tag: "Tag",
  nome: "Nome",
  tipo: "Tipo",
  criada_via: "Criada por",
  prazo: "Prazo",
};

export const OPERADORES: Record<Condicao["operador"], string> = {
  e: "é",
  nao_e: "não é",
  contem: "contém",
  vazio: "está vazio",
  vencido: "está vencido",
  proximos_dias: "vence nos próximos dias",
};

export const ACOES: Record<Acao["tipo"], string> = {
  mandar_mensagem: "Mandar mensagem",
  por_etiqueta: "Pôr etiqueta",
  deixar_nota: "Deixar nota",
  passar_humano: "Passar para humano",
  avisar_sistema: "Avisar outro sistema",
  mudar_status: "Mudar status",
  definir_responsavel: "Definir responsável",
  definir_prioridade: "Definir prioridade",
  comentar: "Comentar",
  mover_lista: "Mover para outra lista",
  por_tag: "Pôr tag",
  tirar_tag: "Tirar tag",
};

// o editor de hoje é o da regra de conversa; as ações de tarefa entram na tela da spec 055-E3
export const ACOES_DE_CONVERSA = Object.fromEntries(
  (
    ["mandar_mensagem", "por_etiqueta", "deixar_nota", "passar_humano", "avisar_sistema"] as const
  ).map((t) => [t, ACOES[t]]),
) as Record<
  "mandar_mensagem" | "por_etiqueta" | "deixar_nota" | "passar_humano" | "avisar_sistema",
  string
>;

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

export function descreverGatilho(r: Pick<Automacao, "gatilho" | "configGatilho">): string {
  const c = r.configGatilho;
  if (r.gatilho === "sem_resposta" && c.horas !== undefined) {
    return `Sem resposta ${DIRECOES[c.direcao ?? "qualquer"]} há ${prazo(c.horas)}`;
  }
  return GATILHOS[r.gatilho];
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
