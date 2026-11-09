import { ehStatus } from "@/api/erro";

import { ErroDaMeta, type AlvoDaMeta, type TipoDoAlvo } from "./api/metas";

export const ROTULO_DO_TIPO_DO_ALVO: Record<TipoDoAlvo, string> = {
  numero: "Número",
  moeda: "Moeda",
  sim_nao: "Sim ou não",
  tarefas: "Tarefas",
};

export const TIPOS_DO_ALVO: readonly TipoDoAlvo[] = ["numero", "moeda", "sim_nao", "tarefas"];

// o prazo é uma data sem hora: vira dd/mm/aaaa sem passar por Date (sem pular de dia no fuso)
export function formatarDia(dia: string | undefined): string {
  if (dia === undefined) return "Sem prazo";
  const [ano, mes, d] = dia.split("-");
  return `${d}/${mes}/${ano}`;
}

export function formatarPorcentagem(progresso: number): string {
  return `${Math.round(progresso * 100)}%`;
}

// moeda pelo código ISO (BRL quando não vem); número com a unidade depois
export function formatarValor(tipo: TipoDoAlvo, valor: number, unidade: string | undefined) {
  if (tipo === "moeda") {
    try {
      return valor.toLocaleString("pt-BR", { style: "currency", currency: unidade ?? "BRL" });
    } catch {
      return `${valor.toLocaleString("pt-BR")} ${unidade ?? ""}`.trim();
    }
  }
  const n = valor.toLocaleString("pt-BR");
  return unidade === undefined || unidade === "" ? n : `${n} ${unidade}`;
}

// o que o alvo mostra ao lado da barra: "R$ 50,00 de R$ 100,00", "3 de 4 tarefas", "Feito"
export function resumoDoAlvo(a: AlvoDaMeta): string {
  if (a.tipo === "sim_nao") return a.feito === true ? "Feito" : "Não feito";
  if (a.tipo === "tarefas") {
    return `${a.tarefasConcluidas ?? 0} de ${a.tarefasTotal ?? 0} tarefas concluídas`;
  }
  const atual = formatarValor(a.tipo, a.atual ?? a.inicio ?? 0, a.unidade);
  return `${atual} de ${formatarValor(a.tipo, a.alvo ?? 0, a.unidade)}`;
}

// tarefas se conta sozinho; os outros a pessoa atualiza
export function ehManual(tipo: TipoDoAlvo): boolean {
  return tipo !== "tarefas";
}

// lê "1.234,56" ou "1234.56"; vazio ou texto que não é número = undefined
export function lerNumero(texto: string): number | undefined {
  const limpo = texto.trim();
  if (limpo === "") return undefined;
  const normal = limpo.includes(",") ? limpo.replace(/\./g, "").replace(",", ".") : limpo;
  const n = Number(normal);
  return Number.isFinite(n) ? n : undefined;
}

export function paraTexto(n: number | undefined): string {
  return n === undefined ? "" : String(n).replace(".", ",");
}

// 422 com o campo no detail fica embaixo do campo (se a tela tem esse campo); 403 é falta de
// permissão; o resto (inclusive o detail "alvos" do limite de 50) é geral
export function erroDosCampos(
  erro: Error | null,
  campos: readonly string[] = [],
): { campo?: string; texto?: string } {
  if (erro === null) return {};
  if (ehStatus(erro, 403)) return { texto: "Só os donos editam esta meta." };
  if (erro instanceof ErroDaMeta) {
    const texto = erro.titulo ?? "Confira o valor deste campo.";
    return erro.campo !== undefined && campos.includes(erro.campo)
      ? { campo: erro.campo, texto }
      : { texto };
  }
  return { texto: "Não foi possível gravar. Confira a conexão e tente de novo." };
}
