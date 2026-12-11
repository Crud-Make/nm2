import type { Canal } from "@/api/tipos";

import { MAXIMO_DE_ETIQUETAS, normalizarEtiquetas } from "./regras/etiquetas";

export type Aba = "fila" | "minhas" | "automatico" | "todas";
export type TipoDeContato = "lead" | "cliente";

export interface FiltrosDaCaixa {
  aba: Aba;
  canal?: Canal;
  naoLidas?: 1;
  tipo?: TipoDeContato;
  parada?: 1;
  comConsulta?: 1;
  busca?: string;
  numero?: string;
  etiquetas?: string[];
  modoEtiquetas?: "ou";
  agente?: string;
  favoritas?: 1;
  esperando?: 1;
  arquivadas?: 1;
  conversa?: string;
  // só existe na leitura da URL: aba desconhecida caiu na Fila e a tela avisa (spec 012, item 6)
  abaInvalida?: 1;
}

export const MINIMO_DA_BUSCA = 2;
const MAXIMO_DA_BUSCA = 80;

// menos de 2 letras não busca (spec 010, cenário 7); o termo vai aparado para a URL e para a API
export function termoDeBusca(texto: unknown): string | undefined {
  if (typeof texto !== "string") return undefined;
  const termo = texto.trim().slice(0, MAXIMO_DA_BUSCA);
  return termo.length >= MINIMO_DA_BUSCA ? termo : undefined;
}

// auxiliar é tudo menos a aba (spec 012, item 16)
export function haFiltro({
  canal,
  naoLidas,
  tipo,
  parada,
  comConsulta,
  busca,
  numero,
  etiquetas,
  agente,
  favoritas,
  esperando,
  arquivadas,
}: FiltrosDaCaixa): boolean {
  return (
    canal !== undefined ||
    naoLidas === 1 ||
    tipo !== undefined ||
    parada === 1 ||
    comConsulta === 1 ||
    busca !== undefined ||
    numero !== undefined ||
    etiquetas !== undefined ||
    agente !== undefined ||
    favoritas === 1 ||
    esperando === 1 ||
    arquivadas === 1
  );
}

// "Limpar filtros" desliga os auxiliares e mantém a aba (spec 012, item 16)
export const SEM_FILTROS: Partial<FiltrosDaCaixa> = {
  busca: undefined,
  canal: undefined,
  naoLidas: undefined,
  tipo: undefined,
  parada: undefined,
  comConsulta: undefined,
  numero: undefined,
  etiquetas: undefined,
  modoEtiquetas: undefined,
  agente: undefined,
  favoritas: undefined,
  esperando: undefined,
  arquivadas: undefined,
};

const abas: readonly Aba[] = ["fila", "minhas", "automatico", "todas"];

function ehAba(valor: unknown): valor is Aba {
  return abas.some((aba) => aba === valor);
}

function ehTipo(valor: unknown): valor is TipoDeContato {
  return valor === "lead" || valor === "cliente";
}

const ligado = (valor: unknown) => valor === 1 || valor === "1";

function ehCanal(valor: unknown): valor is Canal {
  return valor === "whatsapp" || valor === "instagram";
}

function textoNaoVazio(valor: unknown): string | undefined {
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

// o agente vai como uuid para a API; outro texto na URL vira "sem filtro"
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
function uuidDaUrl(valor: unknown): string | undefined {
  return typeof valor === "string" && UUID.test(valor) ? valor : undefined;
}

// só etiquetas válidas, até 20; a lista vazia vira "sem filtro"
function etiquetasDaUrl(valor: unknown): string[] | undefined {
  if (!Array.isArray(valor)) return undefined;
  const textos = valor.filter(
    (item): item is string => typeof item === "string",
  );
  const validas = normalizarEtiquetas(textos).slice(0, MAXIMO_DE_ETIQUETAS);
  return validas.length > 0 ? validas : undefined;
}

// aba desconhecida avisa; sem aba ou o "precisa" de link salvo cai na Fila calado (spec 012, Riscos)
function abaInvalida(valor: unknown): 1 | undefined {
  return valor === undefined || valor === "precisa" || ehAba(valor)
    ? undefined
    : 1;
}

// filtro inválido na URL vira "sem filtro" (spec 003, cenário 6); sem aba, "precisa" ou aba inválida = Fila (spec 012, item 6)
export function validarBusca(busca: Record<string, unknown>): FiltrosDaCaixa {
  const {
    aba,
    canal,
    naoLidas,
    tipo,
    parada,
    comConsulta,
    numero,
    etiquetas,
    modoEtiquetas,
    agente,
    favoritas,
    esperando,
    arquivadas,
    conversa,
  } = busca;
  return {
    aba: ehAba(aba) ? aba : "fila",
    abaInvalida: abaInvalida(aba),
    canal: ehCanal(canal) ? canal : undefined,
    naoLidas: ligado(naoLidas) ? 1 : undefined,
    tipo: ehTipo(tipo) ? tipo : undefined,
    parada: ligado(parada) ? 1 : undefined,
    comConsulta: ligado(comConsulta) ? 1 : undefined,
    busca: termoDeBusca(busca.busca),
    numero: textoNaoVazio(numero),
    etiquetas: etiquetasDaUrl(etiquetas),
    modoEtiquetas: modoEtiquetas === "ou" ? "ou" : undefined,
    agente: uuidDaUrl(agente),
    favoritas: ligado(favoritas) ? 1 : undefined,
    esperando: ligado(esperando) ? 1 : undefined,
    arquivadas: ligado(arquivadas) ? 1 : undefined,
    conversa: textoNaoVazio(conversa),
  };
}
