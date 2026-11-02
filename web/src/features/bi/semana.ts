const FUSO = "America/Sao_Paulo";

export const NOME_DO_FATO: Record<string, string> = {
  assunto_procurado: "Disse o que procura",
  pagamento_prometido: "Prometeu pagar",
  pagamento_informado: "Disse que pagou",
  comprovante: "Mandou comprovante",
  documento_recebido: "Mandou documento",
  proposta_aceita: "Aceitou a proposta",
  proposta_recusada: "Recusou a proposta",
  reuniao_pedida: "Pediu reunião",
  duvida_andamento: "Perguntou do processo",
  reclamacao: "Reclamou",
};

// segunda-feira no fuso de São Paulo, não em UTC (spec 039, problema 3)
export function segundaDaSemana(agora: Date): string {
  const hoje = new Intl.DateTimeFormat("en-CA", { timeZone: FUSO }).format(agora);
  const data = new Date(`${hoje}T00:00:00Z`);
  const dia = data.getUTCDay();
  data.setUTCDate(data.getUTCDate() - (dia === 0 ? 6 : dia - 1));
  return data.toISOString().slice(0, 10);
}

// "2026-10-26" ou data-hora ISO viram dd/mm no fuso do escritório
export function diaMes(iso: string): string {
  if (iso.length === 10) return `${iso.slice(8, 10)}/${iso.slice(5, 7)}`;
  return new Date(iso).toLocaleDateString("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    timeZone: FUSO,
  });
}

export function variacao(agora: number, antes: number): number | null {
  if (antes === 0) return agora === 0 ? 0 : null;
  return Math.round(((agora - antes) / antes) * 100);
}
