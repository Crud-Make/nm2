import type { Canal } from "@/api/tipos";

export type Aba = "precisa" | "todas";
export type TipoDeContato = "lead" | "cliente";

export interface FiltrosDaCaixa {
  aba: Aba;
  canal?: Canal;
  naoLidas?: 1;
  tipo?: TipoDeContato;
  parada?: 1;
  busca?: string;
  conversa?: string;
}

export const MINIMO_DA_BUSCA = 2;
const MAXIMO_DA_BUSCA = 80;

// menos de 2 letras não busca (spec 010, cenário 7); o termo vai aparado para a URL e para a API
export function termoDeBusca(texto: unknown): string | undefined {
  if (typeof texto !== "string") return undefined;
  const termo = texto.trim().slice(0, MAXIMO_DA_BUSCA);
  return termo.length >= MINIMO_DA_BUSCA ? termo : undefined;
}

export function haFiltro({ canal, naoLidas, tipo, parada, busca }: FiltrosDaCaixa): boolean {
  return (
    canal !== undefined ||
    naoLidas === 1 ||
    tipo !== undefined ||
    parada === 1 ||
    busca !== undefined
  );
}

function ehTipo(valor: unknown): valor is TipoDeContato {
  return valor === "lead" || valor === "cliente";
}

const ligado = (valor: unknown) => valor === 1 || valor === "1";

function ehCanal(valor: unknown): valor is Canal {
  return valor === "whatsapp" || valor === "instagram";
}

// filtro inválido na URL vira "sem filtro" em vez de erro (spec 003, cenário 6); a aba padrão é "Precisa de você"
export function validarBusca(busca: Record<string, unknown>): FiltrosDaCaixa {
  const { aba, canal, naoLidas, tipo, parada, conversa } = busca;
  return {
    aba: aba === "todas" ? aba : "precisa",
    canal: ehCanal(canal) ? canal : undefined,
    naoLidas: ligado(naoLidas) ? 1 : undefined,
    tipo: ehTipo(tipo) ? tipo : undefined,
    parada: ligado(parada) ? 1 : undefined,
    busca: termoDeBusca(busca.busca),
    conversa: typeof conversa === "string" && conversa !== "" ? conversa : undefined,
  };
}
