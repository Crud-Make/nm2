import type { CorpoAceite, PropostaAgente } from "./api/agente";

export type Faltando = PropostaAgente["faltando"][number];
export type Completado = Partial<Record<Faltando, string>>;

const PRIORIDADES: Record<NonNullable<PropostaAgente["rascunho"]["prioridade"]>, string> = {
  baixa: "Baixa",
  media: "Média",
  alta: "Alta",
  urgente: "Urgente",
};

// sem prioridade no rascunho, a linha não aparece: o cartão não inventa dado
export function rotuloDaPrioridade(
  p: PropostaAgente["rascunho"]["prioridade"],
): string | undefined {
  return p === undefined ? undefined : PRIORIDADES[p];
}

export function faltaAlgo(faltando: Faltando[], completado: Completado): boolean {
  return faltando.some((campo) => (completado[campo] ?? "").trim() === "");
}

// o campo datetime-local vem como "2026-11-20T18:00", hora de Brasília (sem horário de verão)
export function prazoDoCampo(valor: string): string {
  return `${valor}:00-03:00`;
}

// só vai no corpo o que a pessoa completou; o resto fica o do rascunho (contrato)
export function corpoDoAceite(faltando: Faltando[], completado: Completado): CorpoAceite {
  const corpo: CorpoAceite = {};
  const valor = (campo: Faltando) => (faltando.includes(campo) ? completado[campo]?.trim() : "");
  const descricao = valor("descricao");
  const responsavelId = valor("responsavel");
  const prazo = valor("prazo");
  if (descricao) corpo.descricao = descricao;
  if (responsavelId) corpo.responsavelId = responsavelId;
  if (prazo) {
    corpo.prazo = prazoDoCampo(prazo);
    corpo.prazoComHora = true;
  }
  return corpo;
}
