import type { components } from "@/api/esquema";

export type Candidato = components["schemas"]["Candidato"];
export type CandidatoDetalhe = components["schemas"]["CandidatoDetalhe"];
export type CandidatoCriado = components["schemas"]["CandidatoCriado"];
export type CandidatoPublico = components["schemas"]["CandidatoPublico"];
export type StatusCandidato = components["schemas"]["StatusCandidato"];
export type AnaliseAssinatura = components["schemas"]["AnaliseAssinatura"];
export type DecisaoAssinatura = "aceita" | "recusada";
export type DecisaoCandidato = "aprovado" | "rejeitado";

const ORDEM: readonly StatusCandidato[] = [
  "registrado",
  "agendado",
  "entrevistado",
  "aprovado",
  "rejeitado",
];

export const STATUS: Record<StatusCandidato, string> = {
  registrado: "Registrado",
  agendado: "Agendado",
  entrevistado: "Entrevistado",
  aprovado: "Aprovado",
  rejeitado: "Rejeitado",
};

export const ASSINATURA: Record<Candidato["assinatura"], string> = {
  pendente: "Pendente",
  aceita: "Aceita",
  recusada: "Recusada",
};

const CLASSE: Record<StatusCandidato, string> = {
  registrado: "border-canal-acento/30 bg-canal-acento-suave text-canal-acento-texto",
  agendado: "border-amber-200 bg-amber-500/15 text-amber-800 dark:text-amber-300",
  entrevistado: "border-border bg-muted text-foreground",
  aprovado: "border-emerald-200 bg-emerald-500/15 text-emerald-800 dark:text-emerald-300",
  rejeitado: "border-destructive/30 bg-destructive/10 text-destructive",
};

export function classeDoStatus(status: StatusCandidato): string {
  return CLASSE[status];
}

export function statusDe(valor: string): StatusCandidato | undefined {
  return ORDEM.find((item) => item === valor);
}

export type Entrevista = components["schemas"]["Entrevista"];
export type AvaliacaoEntrevista = components["schemas"]["AvaliacaoEntrevista"];

export const RECOMENDACAO: Record<NonNullable<AvaliacaoEntrevista["recomendacao"]>, string> = {
  contratar: "Contratar",
  considerar: "Considerar",
  nao_recomendado: "Não recomendado",
};
