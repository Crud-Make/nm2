import type { NovoRecebimento } from "./api/recebimentos";

export interface ClienteEscolhido {
  id: string;
  nome: string;
}

export interface Formulario {
  tipo: "administrativo" | "judicial";
  cliente: ClienteEscolhido | null;
  responsavelId: string;
  situacaoAtual: string;
  observacoes: string;
  numeroBeneficio: string;
  tipoBeneficio: string;
  dataDeferimento: string;
  dataPrevistaPagamento: string;
  valorMensalCentavos: number;
  valorAtrasadosCentavos: number;
  tipoPagamento: "rpv" | "precatorio";
  numeroProcesso: string;
  tribunal: string;
  vara: string;
  dataExpedicao: string;
  dataMigracaoRpv: string;
  prazoEsperadoDias: string;
  valorCentavos: number;
  bancoResponsavel: string;
}

export const FORMULARIO_VAZIO: Formulario = {
  tipo: "administrativo",
  cliente: null,
  responsavelId: "",
  situacaoAtual: "",
  observacoes: "",
  numeroBeneficio: "",
  tipoBeneficio: "",
  dataDeferimento: "",
  dataPrevistaPagamento: "",
  valorMensalCentavos: 0,
  valorAtrasadosCentavos: 0,
  tipoPagamento: "rpv",
  numeroProcesso: "",
  tribunal: "",
  vara: "",
  dataExpedicao: "",
  dataMigracaoRpv: "",
  prazoEsperadoDias: "60",
  valorCentavos: 0,
  bancoResponsavel: "",
};

function limpo(valor: string): string | undefined {
  const texto = valor.trim();
  return texto === "" ? undefined : texto;
}

function data(valor: string): string | undefined {
  return valor === "" ? undefined : valor;
}

function positivo(centavos: number): number | undefined {
  return centavos > 0 ? centavos : undefined;
}

function prazo(valor: string): number | undefined {
  const dias = Number(valor);
  return Number.isInteger(dias) && dias > 0 ? dias : undefined;
}

export function corpoDe(e: Formulario): NovoRecebimento | null {
  if (e.cliente === null) return null;
  const comum = {
    tipo: e.tipo,
    clienteId: e.cliente.id,
    responsavelId: limpo(e.responsavelId),
    situacaoAtual: limpo(e.situacaoAtual),
    observacoes: limpo(e.observacoes),
  };
  return e.tipo === "administrativo"
    ? { ...comum, ...administrativo(e) }
    : { ...comum, ...judicial(e) };
}

function administrativo(e: Formulario): Partial<NovoRecebimento> {
  return {
    numeroBeneficio: limpo(e.numeroBeneficio),
    tipoBeneficio: limpo(e.tipoBeneficio),
    dataDeferimento: data(e.dataDeferimento),
    dataPrevistaPagamento: data(e.dataPrevistaPagamento),
    valorMensalCentavos: positivo(e.valorMensalCentavos),
    valorAtrasadosCentavos: positivo(e.valorAtrasadosCentavos),
  };
}

function judicial(e: Formulario): Partial<NovoRecebimento> {
  return {
    tipoPagamento: e.tipoPagamento,
    numeroProcesso: limpo(e.numeroProcesso),
    tribunal: limpo(e.tribunal),
    vara: limpo(e.vara),
    dataExpedicao: data(e.dataExpedicao),
    dataMigracaoRpv: data(e.dataMigracaoRpv),
    prazoEsperadoDias: prazo(e.prazoEsperadoDias),
    valorCentavos: positivo(e.valorCentavos),
    bancoResponsavel: limpo(e.bancoResponsavel),
  };
}
