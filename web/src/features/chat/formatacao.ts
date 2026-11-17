import { ErroDaApi } from "@/api/erro";

import type { ConversaChat } from "./api/chat";

const FUSO = "America/Sao_Paulo";

const DIA = new Intl.DateTimeFormat("en-CA", {
  timeZone: FUSO,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});
const HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
const CURTA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
});
function diaDe(data: Date): string {
  return DIA.format(data);
}

export function iniciais(nome: string): string {
  const letras = nome
    .trim()
    .split(/\s+/)
    .filter((parte) => parte !== "")
    .slice(0, 2)
    .map((parte) => parte[0]?.toUpperCase() ?? "")
    .join("");
  return letras === "" ? "?" : letras;
}

export function horaDaLista(iso: string, agora = new Date()): string {
  const quando = new Date(iso);
  const dia = diaDe(quando);
  if (dia === diaDe(agora)) return HORA.format(quando);
  if (dia === diaDe(new Date(agora.getTime() - 86_400_000))) return "Ontem";
  return CURTA.format(quando);
}

export function previa(conversa: ConversaChat): string {
  const mensagem = conversa.ultimaMensagem;
  if (mensagem === undefined) {
    return conversa.tipo === "canal"
      ? "Canal criado — envie a primeira mensagem"
      : "Nenhuma mensagem ainda";
  }
  if (mensagem.tipo === "audio") return "Mensagem de voz";
  if (mensagem.tipo === "arquivo") return "Arquivo";
  return mensagem.texto;
}

export function rotuloNaoLidas(total: number): string {
  return total === 1 ? "1 não lida" : `${total} não lidas`;
}

export function textoDoErro(erro: unknown, reserva: string): string {
  if (erro instanceof ErroDaApi && erro.titulo !== undefined && erro.titulo !== "")
    return erro.titulo;
  return reserva;
}

const DATA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
});

// Separador entre os dias da conversa (spec 041, item 5): "Hoje", "Ontem" ou dd/mm/aaaa.
export function separadorDoDia(iso: string, agora = new Date()): string {
  const quando = new Date(iso);
  const dia = diaDe(quando);
  if (dia === diaDe(agora)) return "Hoje";
  if (dia === diaDe(new Date(agora.getTime() - 86_400_000))) return "Ontem";
  return DATA.format(quando);
}

export function horaDaMensagem(iso: string): string {
  return HORA.format(new Date(iso));
}

const DATA_E_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// prazo da tarefa: dd/mm/aaaa, com hh:mm só quando o prazo tem hora
export function prazoLegivel(iso: string, comHora: boolean): string {
  const quando = new Date(iso);
  return comHora ? DATA_E_HORA.format(quando).replace(",", "") : DATA.format(quando);
}
