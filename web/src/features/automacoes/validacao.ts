import { ErroDaApi } from "@/api/erro";

import type { Acao, Condicao } from "./api/automacoes";
import { contarCondicoes, LIMITES, type Rascunho } from "./regra";

// os erros de condição vão pelo número do item da lista: as condições de um grupo levam o número do grupo, como no
// 422 do servidor (validar.go, validarCondicoes)
export interface Erros {
  nome?: string;
  prazo?: string;
  escopo?: string;
  condicoes: Record<number, string>;
  acoes: Record<number, string>;
  semAcao?: string;
  condicao?: string;
  geral?: string;
}

const vazio = (t?: string) => t === undefined || t.trim() === "";

function erroDaAcaoDeConversa(a: Acao): string | undefined {
  if (a.tipo === "mandar_mensagem") {
    if (vazio(a.texto)) return "Escreva a mensagem.";
    if (a.templateId === undefined) return "Escolha o template de reserva.";
  }
  if (a.tipo === "por_etiqueta" && (a.etiquetas ?? []).length === 0) return "Diga a etiqueta.";
  if (a.tipo === "deixar_nota" && vazio(a.nota)) return "Escreva a nota.";
  if (a.tipo === "passar_humano" && vazio(a.motivo)) return "Diga o motivo.";
  if (a.tipo === "avisar_sistema" && a.destinoId === undefined) return "Escolha o destino.";
  return undefined;
}

// campo obrigatório da ação de tarefa, como o catálogo manda; a lista de pessoas vazia vale (substituir tira todos)
function faltaCampo(a: Acao, nome: string): boolean {
  const valor: unknown = Object.entries(a).find(([k]) => k === nome)?.[1];
  return valor === undefined || (typeof valor === "string" && valor.trim() === "");
}

export type ObrigatoriosDe = (tipo: Acao["tipo"]) => readonly string[];

function erroDaAcao(a: Acao, obrigatorios: ObrigatoriosDe): string | undefined {
  const conversa = erroDaAcaoDeConversa(a);
  if (conversa !== undefined) return conversa;
  return obrigatorios(a.tipo).some((nome) => faltaCampo(a, nome))
    ? "Preencha os campos da ação."
    : undefined;
}

function erroDaCondicao(c: Condicao): string | undefined {
  if (c.operador === "vazio" || c.operador === "vencido") return undefined;
  if (c.operador === "proximos_dias") {
    const n = Number(c.valor);
    return Number.isInteger(n) && n >= 1 && n <= 365
      ? undefined
      : "Use um número de dias de 1 a 365.";
  }
  return c.valor.trim() === "" ? "Condição incompleta: preencha o valor." : undefined;
}

function validarCondicoes(r: Rascunho, erros: Erros) {
  r.itens.forEach((item, i) => {
    const erro = item.condicoes.map(erroDaCondicao).find((e) => e !== undefined);
    if (erro !== undefined) erros.condicoes[i] = erro;
  });
  const limite = LIMITES[r.alvo].condicoes;
  if (contarCondicoes(r.itens) > limite) {
    erros.condicao = `Até ${limite} condições, somando as dos grupos.`;
  }
}

// mesma validação do servidor: nada incompleto é descartado em silêncio
export function validar(r: Rascunho, obrigatorios: ObrigatoriosDe): Erros {
  const erros: Erros = { condicoes: {}, acoes: {} };
  if (r.nome.trim() === "") erros.nome = "Dê um nome à regra.";
  const prazoValido = Number.isInteger(r.quantidade) && r.quantidade >= 1;
  if (r.gatilho === "sem_resposta" && !prazoValido)
    erros.prazo = "Use um número inteiro a partir de 1.";
  if (r.alvo === "tarefa" && r.escopo.fontes?.length === 0) {
    erros.escopo = "Escolha ao menos uma fonte.";
  }
  validarCondicoes(r, erros);
  r.acoes.forEach((a, i) => {
    const erro = erroDaAcao(a, obrigatorios);
    if (erro !== undefined) erros.acoes[i] = erro;
  });
  if (r.acoes.length === 0) erros.semAcao = "Inclua ao menos uma ação.";
  return erros;
}

export function temErro(e: Erros): boolean {
  const { condicoes, acoes, ...resto } = e;
  const algum = Object.values(resto).some((v) => v !== undefined);
  return algum || Object.keys(condicoes).length > 0 || Object.keys(acoes).length > 0;
}

function lugarDoTitulo(titulo: string, r: Rascunho, erros: Erros) {
  const acaoCom = (tipo: Acao["tipo"]) => r.acoes.findIndex((a) => a.tipo === tipo);
  const alvo = /template/i.test(titulo)
    ? acaoCom("mandar_mensagem")
    : /destino/i.test(titulo)
      ? acaoCom("avisar_sistema")
      : -1;
  const condicao = /condi[çc][ãa]o (\d+)/i.exec(titulo)?.[1];
  const acao = /a[çc][ãa]o (\d+)/i.exec(titulo)?.[1];
  if (acao !== undefined) erros.acoes[Number(acao) - 1] = titulo;
  else if (alvo >= 0) erros.acoes[alvo] = titulo;
  else if (condicao !== undefined) erros.condicoes[Number(condicao) - 1] = titulo;
  else if (/condi/i.test(titulo)) erros.condicao = titulo;
  else if (/escopo/i.test(titulo)) erros.escopo = titulo;
  else if (/sem resposta|horas/i.test(titulo)) erros.prazo = titulo;
  else if (/nome/i.test(titulo)) erros.nome = titulo;
  else erros.geral = titulo;
}

// o 422 só traz o title: ele diz qual parte da regra o servidor recusou
export function errosDoServidor(erro: Error | null, r: Rascunho): Erros {
  const erros: Erros = { condicoes: {}, acoes: {} };
  if (erro === null) return erros;
  if (!(erro instanceof ErroDaApi) || erro.status !== 422) {
    erros.geral = "Não foi possível salvar a regra. Tente de novo.";
    return erros;
  }
  lugarDoTitulo(erro.titulo ?? "Regra recusada.", r, erros);
  return erros;
}
