import { ehStatus, ErroDaApi } from "@/api/erro";

import type { Papel } from "./api/agentes";

// nome e função de cada papel na língua do escritório; a tela nunca escreve "IA" (spec 003)
export const PAPEIS: Record<Papel, { nome: string; funcao: string }> = {
  atendimento: {
    nome: "Atendimento automático",
    funcao:
      "Responde o cliente no WhatsApp e no Instagram e passa ao advogado o que precisa de pessoa.",
  },
  operador: {
    nome: "Organização da ficha",
    funcao:
      "Escreve o resumo e os compromissos de cada conversa e preenche o nome do cliente quando ele diz.",
  },
};

// mesma régua do servidor (contrato: minLength/maxLength, contados em caracteres, não em bytes)
export const INSTRUCOES_MIN = 10;
export const INSTRUCOES_MAX = 20_000;
export const PALAVRAS_MAX = 20;
export const PALAVRA_MAX = 60;

export const contarCaracteres = (texto: string) => Array.from(texto).length;

const numero = new Intl.NumberFormat("pt-BR");
export const formatarNumero = (valor: number) => numero.format(valor);

const dataHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
  timeZone: "America/Sao_Paulo",
});
export const formatarDataHora = (iso: string) => dataHora.format(new Date(iso)).replace(",", "");

// 409 e 400 trazem no title o que impede (ex.: "Nenhum canal conectado"); o resto vira texto genérico
export function mensagemDoErro(erro: Error, padrao: string): string {
  if (ehStatus(erro, 403)) return "Só um admin muda o agente.";
  if (
    erro instanceof ErroDaApi &&
    (erro.status === 409 || erro.status === 400) &&
    erro.titulo !== undefined
  ) {
    return erro.titulo;
  }
  return padrao;
}
