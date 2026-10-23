import type { Canal } from "@/api/tipos";

export type Aba = "precisa" | "todas" | "movimentacoes";

export interface FiltrosDaCaixa {
  aba: Aba;
  canal?: Canal;
  naoLidas?: 1;
  conversa?: string;
  // aba Movimentações: filtro e movimentação aberta (spec 004)
  semCliente?: 1;
  movimentacao?: string;
}

function ehCanal(valor: unknown): valor is Canal {
  return valor === "whatsapp" || valor === "instagram";
}

// filtro inválido na URL vira "sem filtro" em vez de erro (spec 003, cenário 6); a aba padrão é "Precisa de você"
export function validarBusca(busca: Record<string, unknown>): FiltrosDaCaixa {
  const { aba, canal, naoLidas, conversa, semCliente, movimentacao } = busca;
  return {
    aba: aba === "todas" || aba === "movimentacoes" ? aba : "precisa",
    canal: ehCanal(canal) ? canal : undefined,
    naoLidas: naoLidas === 1 || naoLidas === "1" ? 1 : undefined,
    conversa: typeof conversa === "string" && conversa !== "" ? conversa : undefined,
    semCliente: semCliente === 1 || semCliente === "1" ? 1 : undefined,
    movimentacao:
      typeof movimentacao === "string" && movimentacao !== "" ? movimentacao : undefined,
  };
}
