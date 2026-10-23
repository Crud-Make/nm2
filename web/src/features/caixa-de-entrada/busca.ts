import type { Canal } from "@/api/tipos";

export type Aba = "precisa" | "todas";

export interface FiltrosDaCaixa {
  aba: Aba;
  canal?: Canal;
  naoLidas?: 1;
  conversa?: string;
}

function ehCanal(valor: unknown): valor is Canal {
  return valor === "whatsapp" || valor === "instagram";
}

// filtro inválido na URL vira "sem filtro" em vez de erro (spec 003, cenário 6); a aba padrão é "Precisa de você"
export function validarBusca(busca: Record<string, unknown>): FiltrosDaCaixa {
  const { aba, canal, naoLidas, conversa } = busca;
  return {
    aba: aba === "todas" ? "todas" : "precisa",
    canal: ehCanal(canal) ? canal : undefined,
    naoLidas: naoLidas === 1 || naoLidas === "1" ? 1 : undefined,
    conversa: typeof conversa === "string" && conversa !== "" ? conversa : undefined,
  };
}
