import type { Recebimento } from "./api/recebimentos";
import { calcularPrazo, diasDesde } from "./prazo";

export interface Indicadores {
  totalAdministrativos: number;
  totalRpvs: number;
  totalPrecatorios: number;
  valorTotal: number;
  valorProximos30: number;
  administrativosAtrasados: number;
  rpvsAtrasados: number;
  emAcompanhamento: number;
}

export type FiltroTipo = "todos" | "administrativo" | "rpv" | "precatorio";

export interface Filtros {
  busca: string;
  tipo: FiltroTipo;
  responsavelId: string;
  somenteAtrasados: boolean;
}

export const FILTROS_INICIAIS: Filtros = {
  busca: "",
  tipo: "todos",
  responsavelId: "todos",
  somenteAtrasados: false,
};

function liberacaoEm30Dias(data: string | undefined, agora: Date): boolean {
  if (data === undefined || data === "") return false;
  const dias = diasDesde(data, agora);
  return dias <= 0 && dias >= -30;
}

export function indicadoresDe(
  ativos: readonly Recebimento[],
  agora = new Date(),
): Indicadores {
  let administrativos = 0;
  let rpvs = 0;
  let precatorios = 0;
  let valorTotal = 0;
  let valorProximos30 = 0;
  let administrativosAtrasados = 0;
  let rpvsAtrasados = 0;
  for (const r of ativos) {
    valorTotal += r.valorAguardandoCentavos;
    const prazo = calcularPrazo(r, agora);
    if (r.tipo === "administrativo") {
      administrativos += 1;
      if (prazo.atrasado) administrativosAtrasados += 1;
      if (liberacaoEm30Dias(r.dataPrevistaPagamento, agora)) {
        valorProximos30 += r.valorAguardandoCentavos;
      }
    } else if (r.tipoPagamento === "rpv") {
      rpvs += 1;
      if (prazo.atrasado) rpvsAtrasados += 1;
    } else if (r.tipoPagamento === "precatorio") {
      precatorios += 1;
    }
  }
  return {
    totalAdministrativos: administrativos,
    totalRpvs: rpvs,
    totalPrecatorios: precatorios,
    valorTotal,
    valorProximos30,
    administrativosAtrasados,
    rpvsAtrasados,
    emAcompanhamento: ativos.length,
  };
}

export function valorPorColaborador(
  ativos: readonly Recebimento[],
): { nome: string; valor: number }[] {
  const mapa = new Map<string, number>();
  for (const r of ativos) {
    const nome = r.responsavel?.nome ?? "Sem responsável";
    mapa.set(nome, (mapa.get(nome) ?? 0) + r.valorAguardandoCentavos);
  }
  return [...mapa.entries()]
    .map(([nome, valor]) => ({ nome, valor }))
    .sort((a, b) => b.valor - a.valor || a.nome.localeCompare(b.nome, "pt-BR"));
}

function casaTipo(r: Recebimento, tipo: FiltroTipo): boolean {
  if (tipo === "todos") return true;
  if (tipo === "administrativo") return r.tipo === "administrativo";
  return r.tipoPagamento === tipo;
}

function casaBusca(r: Recebimento, busca: string): boolean {
  const q = busca.trim().toLowerCase();
  if (q === "") return true;
  const campos = [
    r.cliente.nome,
    r.numeroBeneficio ?? "",
    r.numeroProcesso ?? "",
  ];
  return campos.some((campo) => campo.toLowerCase().includes(q));
}

export function filtrar(
  ativos: readonly Recebimento[],
  filtros: Filtros,
  agora = new Date(),
): Recebimento[] {
  return ativos.filter((r) => {
    if (!casaTipo(r, filtros.tipo)) return false;
    if (
      filtros.responsavelId !== "todos" &&
      r.responsavel?.id !== filtros.responsavelId
    ) {
      return false;
    }
    if (filtros.somenteAtrasados && !calcularPrazo(r, agora).atrasado)
      return false;
    return casaBusca(r, filtros.busca);
  });
}

export interface Mes {
  mes: string;
  previsto: number;
  recebido: number;
}

function mesPrevisto(r: Recebimento): string | undefined {
  if (r.dataPrevistaPagamento) return r.dataPrevistaPagamento.slice(0, 7);
  if (!r.dataMigracaoRpv || r.prazoEsperadoDias === undefined) return undefined;
  const d = new Date(`${r.dataMigracaoRpv}T12:00:00Z`);
  d.setUTCDate(d.getUTCDate() + r.prazoEsperadoDias);
  return d.toISOString().slice(0, 7);
}

// shortcut: o contrato não tem data de pagamento; o mês do "pago" é o de atualizadoEm. Trocar quando houver pagoEm.
export function evolucaoPorMes(
  itens: readonly Recebimento[],
  meses = 12,
): Mes[] {
  const mapa = new Map<string, Mes>();
  const de = (mes: string) =>
    mapa.get(mes) ?? mapa.set(mes, { mes, previsto: 0, recebido: 0 }).get(mes)!;
  for (const r of itens) {
    if (r.status === "cancelado") continue;
    const previsto = mesPrevisto(r);
    if (previsto) de(previsto).previsto += r.valorAguardandoCentavos;
    if (r.status === "pago")
      de(r.atualizadoEm.slice(0, 7)).recebido += r.valorAguardandoCentavos;
  }
  return [...mapa.values()]
    .sort((a, b) => a.mes.localeCompare(b.mes))
    .slice(-meses);
}
