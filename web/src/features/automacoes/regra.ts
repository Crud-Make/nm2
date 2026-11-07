import { ErroDaApi } from "@/api/erro";

import type { Acao, Automacao, Condicao, EntradaAutomacao, ItemCondicao } from "./api/automacoes";

export const MAXIMO = 10;

// o editor guarda o prazo em horas ou dias; o contrato só conhece horas. Os grupos OU (spec 055) o editor ainda não
// mostra: ficam guardados à parte e voltam inteiros ao salvar
export interface Rascunho extends Omit<EntradaAutomacao, "condicoes"> {
  condicoes: Condicao[];
  grupos: ItemCondicao[];
  quantidade: number;
  unidade: "horas" | "dias";
}

const simples = (c: ItemCondicao): c is Condicao => !("ou" in c);

export function rascunhoDe(r?: Automacao): Rascunho {
  const horas = r?.configGatilho?.horas ?? 48;
  const emDias = horas % 24 === 0;
  return {
    nome: r?.nome ?? "",
    gatilho: r?.gatilho ?? "lead.recebido",
    configGatilho: r?.configGatilho ?? {},
    condicoes: (r?.condicoes ?? []).filter(simples),
    grupos: (r?.condicoes ?? []).filter((c) => !simples(c)),
    acoes: r?.acoes ?? [],
    quantidade: emDias ? horas / 24 : horas,
    unidade: emDias ? "dias" : "horas",
  };
}

export function entradaDe(r: Rascunho): EntradaAutomacao {
  const condicoes = [...r.condicoes, ...r.grupos];
  const base = { nome: r.nome.trim(), gatilho: r.gatilho, condicoes, acoes: r.acoes };
  if (r.gatilho === "sem_resposta") {
    const horas = r.unidade === "dias" ? r.quantidade * 24 : r.quantidade;
    return { ...base, configGatilho: { horas, direcao: r.configGatilho?.direcao ?? "do_cliente" } };
  }
  if (r.gatilho === "lead.recebido" && r.configGatilho?.fonteId !== undefined) {
    return { ...base, configGatilho: { fonteId: r.configGatilho.fonteId } };
  }
  return { ...base, configGatilho: {} };
}

export const novaCondicao = (): Condicao => ({ campo: "canal", operador: "e", valor: "" });

export const novaAcao = (tipo: Acao["tipo"]): Acao => ({ tipo });

export interface Erros {
  nome?: string;
  prazo?: string;
  condicoes: Record<number, string>;
  acoes: Record<number, string>;
  semAcao?: string;
  condicao?: string;
  geral?: string;
}

function erroDaAcao(a: Acao): string | undefined {
  const vazio = (t?: string) => t === undefined || t.trim() === "";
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

// mesma validação do servidor: nada incompleto é descartado em silêncio
export function validar(r: Rascunho): Erros {
  const erros: Erros = { condicoes: {}, acoes: {} };
  if (r.nome.trim() === "") erros.nome = "Dê um nome à regra.";
  const prazoValido = Number.isInteger(r.quantidade) && r.quantidade >= 1;
  if (r.gatilho === "sem_resposta" && !prazoValido)
    erros.prazo = "Use um número inteiro a partir de 1.";
  r.condicoes.forEach((c, i) => {
    if (c.valor.trim() === "") erros.condicoes[i] = "Condição incompleta: preencha o valor.";
  });
  r.acoes.forEach((a, i) => {
    const erro = erroDaAcao(a);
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

// o 422 só traz o title: ele diz qual parte da regra o servidor recusou
export function errosDoServidor(erro: Error | null, r: Rascunho): Erros {
  const erros: Erros = { condicoes: {}, acoes: {} };
  if (erro === null) return erros;
  if (!(erro instanceof ErroDaApi) || erro.status !== 422) {
    erros.geral = "Não foi possível salvar a regra. Tente de novo.";
    return erros;
  }
  const titulo = erro.titulo ?? "Regra recusada.";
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
  else if (/sem resposta|horas/i.test(titulo)) erros.prazo = titulo;
  else if (/nome/i.test(titulo)) erros.nome = titulo;
  else erros.geral = titulo;
  return erros;
}
