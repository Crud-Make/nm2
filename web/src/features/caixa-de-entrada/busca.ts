import type { Canal } from "@/api/tipos";

export type Aba = "precisa" | "todas";

export interface FiltrosDaCaixa {
  aba: Aba;
  canal?: Canal;
  naoLidas?: 1;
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

export function haFiltro({ canal, naoLidas, busca }: FiltrosDaCaixa): boolean {
  return canal !== undefined || naoLidas === 1 || busca !== undefined;
}

function ehCanal(valor: unknown): valor is Canal {
  return valor === "whatsapp" || valor === "instagram";
}

// filtro inválido na URL vira "sem filtro" em vez de erro (spec 003, cenário 6); a aba padrão é "Precisa de você"
export function validarBusca(busca: Record<string, unknown>): FiltrosDaCaixa {
  const { aba, canal, naoLidas, conversa } = busca;
  return {
    aba: aba === "todas" ? aba : "precisa",
    canal: ehCanal(canal) ? canal : undefined,
    naoLidas: naoLidas === 1 || naoLidas === "1" ? 1 : undefined,
    busca: termoDeBusca(busca.busca),
    conversa: typeof conversa === "string" && conversa !== "" ? conversa : undefined,
  };
}
