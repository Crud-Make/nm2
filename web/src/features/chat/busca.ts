// ?conversa=<id> abre a conversa direto: é o destino da marcação fora da pasta (spec 070, cenário 10)
export interface BuscaDoChat {
  conversa?: string;
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

// id fora do formato some da URL em vez de abrir nada
export function validarBuscaDoChat(busca: Record<string, unknown>): BuscaDoChat {
  return typeof busca.conversa === "string" && UUID.test(busca.conversa)
    ? { conversa: busca.conversa }
    : {};
}
