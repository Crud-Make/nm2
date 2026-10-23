import type { components } from "@/api/esquema";

export type Conexao = components["schemas"]["Conexao"];

export const NOMES: Record<Conexao["tipo"], string> = {
  whatsapp: "WhatsApp",
  instagram: "Instagram",
  outlook: "E-mail Outlook",
  google_agenda: "Google Agenda",
};

export const SITUACOES: Record<Conexao["situacao"], string> = {
  conectado: "Conectado",
  nao_conectado: "Não conectado",
  caiu: "Caiu",
  vence_logo: "Vence logo",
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

// dd/mm/aaaa hh:mm, como o escritório escreve
export function dataEHora(iso: string): string {
  return formato.format(new Date(iso)).replace(",", "");
}
