import type { EntregaWebhook, EventoWebhook } from "./api/destinos";

export const EVENTOS: Record<EventoWebhook, string> = {
  "lead.recebido": "Lead novo",
  "mensagem.recebida": "Mensagem recebida",
  "mensagem.enviada": "Mensagem enviada",
  "reuniao.marcada": "Reunião marcada",
  "reuniao.desmarcada": "Reunião desmarcada",
  "conversa.passada_humano": "Conversa passada para humano",
  "contato.etapa_mudou": "Lead mudou de etapa no funil",
};

export const TODOS_OS_EVENTOS = Object.keys(EVENTOS) as EventoWebhook[];

// o histórico também traz o teste.v1, que não é evento de cadastro
export function rotuloDoEvento(evento: string): string {
  if (evento === "teste.v1") return "Teste";
  const conhecido = TODOS_OS_EVENTOS.find((e) => e === evento);
  return conhecido === undefined ? evento : EVENTOS[conhecido];
}

export const SITUACOES: Record<EntregaWebhook["status"], string> = {
  pendente: "Na fila",
  entregue: "Entregue",
  falhou: "Falhou",
  parada: "Parada",
};

const formato = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// dd/mm/aaaa hh:mm
export function dataEHora(iso: string): string {
  return formato.format(new Date(iso)).replace(",", "");
}
