import type { ErroDaPlanilha } from "../../api/erro-da-planilha";
import type { Calculo, CampoDoCalculo, GrupoDoCalculo, TipoDeCalculo } from "../../api/planilha";
import type { Erros, Valor, Valores } from "./valores";

/*
 * Contrato entre as três colunas da tela de Cálculos (design.md §6): a casca monta o estado em
 * use-planilha e passa a cada coluna só o que ela mostra.
 */

// coluna 2 — Parâmetros do cálculo (coluna-parametros.tsx)
export type PropsDaColunaParametros = {
  tipo: TipoDeCalculo;
  // os tipos da área ativa, para o seletor quando há mais de um
  tiposDaArea: TipoDeCalculo[];
  aoTrocarTipo: (tipo: string) => void;
  // só os grupos da coluna 2: sem "observacoes", sem os campos das configurações e sem a
  // identificação do processo (número, vara, partes); o "processo" vem se sobrar campo
  grupos: GrupoDoCalculo[];
  valores: Valores;
  erros: Erros;
  // cresce a cada "Calcular": o bloco do primeiro campo com erro abre e recebe o foco
  tentativa: number;
  aoMudar: (chave: string, valor: Valor) => void;
  // troca todos os valores de uma vez (o rascunho guardado no navegador)
  aoRestaurar: (valores: Valores) => void;
  aoCalcular: () => void;
  calculando: boolean;
  calculavel: boolean;
  // o erro do servidor que não aponta campo (índices faltando etc.)
  erroDoServidor: ErroDaPlanilha | null;
  refazendo: boolean;
};

// coluna 3 — Resumo e prévia do PDF (coluna-resumo.tsx)
export type PropsDaColunaResumo = {
  // o cálculo aberto (recém-feito ou escolhido no histórico); null antes de calcular
  calculo: Calculo | null;
  // calculando ou abrindo um cálculo do histórico
  calculando: boolean;
  // falha ao abrir o cálculo do histórico (ex.: de outro escritório)
  erro: string | null;
  aoRefazer: () => void;
};

// os campos de índice, juros, data-base e ajuizamento sobem para "Configurações do cálculo"
const CONFIGURACOES = new Set([
  "regime",
  "correcaoAntes",
  "correcaoTitulo",
  "jurosTitulo",
  "jurosMensal",
  "dataAjuizamento",
  "dataCitacao",
  "dataCalculo",
  "dataConta",
]);

// "dataFinal" só é data-base quando o tipo a chama de data do cálculo (no previdenciário é o último dia devido)
function ehConfiguracao(c: CampoDoCalculo): boolean {
  if (CONFIGURACOES.has(c.chave)) return true;
  return c.chave === "dataFinal" && /data do cálculo/i.test(c.rotulo);
}

// número, vara e partes: o que identifica o processo fica na coluna 1
const IDENTIFICACAO = new Set(["numeroProcesso", "vara", "autor", "reu", "documentoReu"]);

export type GruposSeparados = {
  // coluna 1: identificação do processo e configurações do cálculo
  identificacao: GrupoDoCalculo | null;
  configuracoes: CampoDoCalculo[];
  // coluna 2: o resto, na ordem do catálogo, sem grupo vazio (o "processo" entra com o que não é
  // identificação, ex.: nascimento do alimentando e data do título)
  parametros: GrupoDoCalculo[];
};

export function separarGrupos(tipo: TipoDeCalculo): GruposSeparados {
  const processo = tipo.grupos.find((g) => g.chave === "processo");
  const ident = (processo?.campos ?? []).filter((c) => IDENTIFICACAO.has(c.chave));
  const resto = tipo.grupos.filter((g) => g.chave !== "observacoes");
  const configuracoes = resto.flatMap((g) => g.campos.filter(ehConfiguracao));
  const parametros = resto
    .map((g) => ({
      ...g,
      campos: g.campos.filter(
        (c) => !ehConfiguracao(c) && !(g.chave === "processo" && IDENTIFICACAO.has(c.chave)),
      ),
    }))
    .filter((g) => g.campos.length > 0);
  const identificacao =
    processo === undefined || ident.length === 0 ? null : { ...processo, campos: ident };
  return { identificacao, configuracoes, parametros };
}
