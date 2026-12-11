import { ehStatus } from "@/api/erro";

import type { ItemBiblioteca, TipoDoItem } from "./api/biblioteca";
import type { EscopoDoPrompt } from "./api/prompts";
import { detalheDoErro } from "./api/problema";

export const NOMES_DO_TIPO: Record<TipoDoItem, string> = {
  documento: "Documento",
  peca: "Peça pronta",
  modelo: "Modelo",
  prompt: "Prompt",
  legislacao: "Legislação",
};

export const NOMES_DO_ESCOPO: Record<EscopoDoPrompt, string> = {
  meu: "Só seu",
  compartilhado: "Compartilhado com a equipe",
  escritorio: "Do escritório",
};

// documento e peça só entram no contexto com o texto lido
export const ehArquivo = (item: Pick<ItemBiblioteca, "tipo">) =>
  item.tipo === "documento" || item.tipo === "peca";

export const prontoParaUsar = (item: ItemBiblioteca) =>
  !ehArquivo(item) || item.estado === "pronto";

// 403 traz o motivo (escopo do escritório só com gestor); 409 é nome repetido do mesmo dono
export function mensagemDoPrompt(erro: unknown, acao = "salvar"): string {
  if (ehStatus(erro, 403)) {
    return (
      detalheDoErro(erro) ?? "Só o gestor cria ou muda prompt do escritório."
    );
  }
  if (ehStatus(erro, 409))
    return "Você já tem um prompt com esse nome. Escolha outro.";
  if (ehStatus(erro, 404)) return "Este prompt foi apagado. Volte à lista.";
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Confira o nome e o texto do prompt.";
  return `Não foi possível ${acao} o prompt. Tente de novo.`;
}

// o 409 muda com a ação: no apagar pasta, ainda tem itens ou subpastas; no criar, nome repetido
export function mensagemDaBiblioteca(
  erro: unknown,
  acao: string,
  conflito?: string,
): string {
  if (ehStatus(erro, 409)) {
    return (
      conflito ?? "A pasta não está vazia: tire os itens e as subpastas antes."
    );
  }
  if (ehStatus(erro, 403))
    return detalheDoErro(erro) ?? "Só o dono da pasta pode fazer isso.";
  if (ehStatus(erro, 413)) return "O arquivo passa de 100 MB.";
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Confira o arquivo: só PDF ou .docx.";
  return `Não foi possível ${acao}. Tente de novo.`;
}
