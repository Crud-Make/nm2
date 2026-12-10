import type { components } from "@/api/esquema";

type Consulta = components["schemas"]["Consulta"];
type Evento = Consulta["eventos"][number];
type Acao = NonNullable<Evento["acao"]>;

// vocabulário da tela: nunca "IA" (rules/telas.md)
export const ROTULO_DA_ACAO: Record<Acao, string> = {
  resolvi: "Resolvi",
  preciso_do_cliente: "Preciso de informação do cliente",
  assumir: "Assumir a conversa",
};

export const ROTULO_DO_TIPO: Record<Consulta["tipo"], string> = {
  agendamento: "Agendamento",
  duvida: "Dúvida",
  documento: "Documento",
  financeiro: "Financeiro",
  outro: "Outro",
};

export const ROTULO_DO_AUTOR: Record<
  Consulta["falas"][number]["autor"],
  string
> = {
  cliente: "Cliente",
  agente: "Atendimento automático",
  equipe: "Equipe",
};

const ROTULO_DO_FIM: Record<Consulta["status"], string> = {
  aguardando_equipe: "Esperando a equipe",
  aguardando_cliente: "Esperando o cliente",
  resolvida: "Resolvida",
  assumida: "Conversa assumida",
  cancelada: "Encerrada pelo atendimento automático",
};

export const rotuloDoStatus = (status: Consulta["status"]) =>
  ROTULO_DO_FIM[status];

export function estaAberta(consulta: Consulta): boolean {
  return (
    consulta.status === "aguardando_equipe" ||
    consulta.status === "aguardando_cliente"
  );
}

// uma aberta por conversa (cenário 3); o resto é histórico
export function separarConsultas(consultas: Consulta[]) {
  return {
    aberta: consultas.find(estaAberta),
    fechadas: consultas.filter((c) => !estaAberta(c)),
  };
}

export function quemFez(evento: Evento): string {
  if (evento.quem === "equipe") return evento.usuarioNome ?? "Equipe";
  if (evento.quem === "agente") return "Atendimento automático";
  if (evento.quem === "cliente") return "Cliente";
  return "Sistema";
}

// a última decisão da equipe, ou o fechamento pelo agente (cenário 11)
export function ultimaResposta(consulta: Consulta): Evento | undefined {
  return consulta.eventos.findLast(
    (e) => e.acao !== undefined || e.tipo === "fechada",
  );
}
