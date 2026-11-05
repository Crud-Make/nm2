import type { EntradaDeAtrasados, ResultadoDeAtrasados } from "../api/calculos";
import { dataBr, dinheiro } from "../formatacao";

// vai anexada à inicial; sem a tabela mês a mês o INSS impugna (spec 035, item 13)
export interface DadosDaMemoria {
  escritorio: string;
  entrada: EntradaDeAtrasados;
  resultado: ResultadoDeAtrasados;
  geradoEm: Date;
}

export type Formato = "pdf" | "xlsx" | "docx";

export const COLUNAS_DA_MEMORIA = [
  "Competência",
  "Valor devido",
  "Correção",
  "Juros",
  "Atualizado",
];

// linhas da tabela já em texto, iguais para PDF e Word
export function linhasEmTexto(d: DadosDaMemoria): string[][] {
  return d.resultado.parcelas.map((p) => [
    p.descricao,
    dinheiro(p.valorOriginalCentavos),
    p.prescrita ? "—" : dinheiro(p.correcaoCentavos),
    p.prescrita ? "—" : dinheiro(p.jurosCentavos),
    p.prescrita ? "PRESCRITA" : dinheiro(p.valorAtualizadoCentavos),
  ]);
}

export function parametros(d: DadosDaMemoria): [string, string][] {
  const e = d.entrada;
  const citacao = e.dataCitacao ?? null;
  return [
    ["Início do benefício (DIB)", dataBr(e.dib)],
    ["Renda mensal inicial (RMI)", dinheiro(e.rmiCentavos)],
    ["Cálculo atualizado até", dataBr(e.dataFinal)],
    [citacao ? "Data do ajuizamento" : "Data prevista para protocolo", dataBr(e.dataAjuizamento)],
    ["Data da citação", citacao ? dataBr(citacao) : "Ainda não houve citação"],
    ["Abono anual (13º)", e.incluirDecimoTerceiro ? "Incluído" : "Não incluído"],
    ["Reajuste", e.noSalarioMinimo ? "Pelo salário mínimo" : "Pelo INPC"],
    ["Valores já recebidos", dinheiro(e.jaRecebidoCentavos)],
    [
      "Salário mínimo de referência",
      dinheiro(e.salarioMinimoCentavos ?? Math.round(d.resultado.tetoRpvCentavos / 60)),
    ],
  ];
}

export function textoDoEnquadramento(r: ResultadoDeAtrasados): string {
  const teto = dinheiro(r.tetoRpvCentavos);
  return r.enquadramento === "rpv"
    ? `Dentro do teto da RPV (${teto} = 60 salários mínimos)`
    : `Acima do teto da RPV (${teto}): precatório, salvo renúncia ao excedente`;
}

export function rodape(d: DadosDaMemoria): string {
  return (
    `Índices oficiais do Banco Central até ${d.resultado.indicesAte}. ` +
    `Documento gerado em ${d.geradoEm.toLocaleString("pt-BR")}. ` +
    "Os critérios de correção e juros devem ser conferidos conforme o entendimento do juízo."
  );
}

export function nomeDoArquivo(d: DadosDaMemoria, formato: Formato): string {
  return `memoria-de-calculo-${d.geradoEm.toISOString().slice(0, 10)}.${formato}`;
}

export function baixar(conteudo: Blob, nome: string): void {
  const url = URL.createObjectURL(conteudo);
  const a = document.createElement("a");
  a.href = url;
  a.download = nome;
  a.click();
  // revogar no mesmo tique cancela o download no Safari e no Firefox
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
