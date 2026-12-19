import type { Canal, ConversaResumo } from "@/api/tipos";

const horaMinuto = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
});
const diaDaSemana = new Intl.DateTimeFormat("pt-BR", { weekday: "short" });
const dataCurta = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
});
const diaPorExtenso = new Intl.DateTimeFormat("pt-BR", { weekday: "long" });
const dataPorExtenso = new Intl.DateTimeFormat("pt-BR", {
  day: "numeric",
  month: "long",
});
const MINUTO = 60_000;
const DIA = 24 * 60 * MINUTO;

export function inicioDoDia(data: Date): number {
  return new Date(
    data.getFullYear(),
    data.getMonth(),
    data.getDate(),
  ).getTime();
}

function diasAtras(data: Date, agora: Date): number {
  return Math.round((inicioDoDia(agora) - inicioDoDia(data)) / DIA);
}

export function horarioNaLista(iso: string, agora = new Date()): string {
  const data = new Date(iso);
  const dias = diasAtras(data, agora);
  if (dias === 0) return horaMinuto.format(data);
  if (dias === 1) return "Ontem";
  if (dias < 7) return diaDaSemana.format(data);
  return dataCurta.format(data);
}

// separador de dia do histórico
export function rotuloDoDia(iso: string, agora = new Date()): string {
  const data = new Date(iso);
  const dias = diasAtras(data, agora);
  if (dias === 0) return "Hoje";
  if (dias === 1) return "Ontem";
  if (dias < 7) return diaPorExtenso.format(data);
  return dataPorExtenso.format(data);
}

export function horarioDaMensagem(iso: string): string {
  return horaMinuto.format(new Date(iso));
}

export function tempoDeEspera(iso: string, agora = Date.now()): string {
  const minutos = Math.max(
    0,
    Math.floor((agora - new Date(iso).getTime()) / MINUTO),
  );
  if (minutos < 1) return "agora";
  if (minutos < 60) return `há ${minutos} min`;
  const horas = Math.floor(minutos / 60);
  if (horas < 24) return `há ${horas} h`;
  const dias = Math.floor(horas / 24);
  return dias === 1 ? "há 1 dia" : `há ${dias} dias`;
}

export const nomeDoCanal: Record<Canal, string> = {
  whatsapp: "WhatsApp",
  instagram: "Instagram",
  evolution: "WhatsApp (QR code)",
};

export function nomeDoContato({ contato, canal }: ConversaResumo): string {
  return contato.nome !== ""
    ? contato.nome
    : `Cliente do ${nomeDoCanal[canal]}`;
}

// telefone no WhatsApp; @usuario no Instagram quando conhecido (o IGSID não diz nada a ninguém)
export function identificadorDoContato({
  contato,
  canal,
}: ConversaResumo): string | undefined {
  if (canal === "whatsapp") return contato.telefone;
  return contato.usuario === undefined
    ? undefined
    : `@${contato.usuario.replace(/^@/, "")}`;
}

export function iniciais(nome: string): string {
  const partes = nome
    .replace(/[^\p{L}\s]/gu, "")
    .trim()
    .split(/\s+/);
  const letras =
    (partes[0]?.[0] ?? "") +
    (partes.length > 1 ? (partes.at(-1)?.[0] ?? "") : "");
  return letras.toUpperCase() || "#";
}

const dataEHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

// "30/10/2026 às 09:00", no fuso do escritório
export function dataEHoraDoEscritorio(iso: string): string {
  const partes = Object.fromEntries(
    dataEHora
      .formatToParts(new Date(iso))
      .map((parte) => [parte.type, parte.value]),
  );
  return `${partes.day}/${partes.month}/${partes.year} às ${partes.hour}:${partes.minute}`;
}
