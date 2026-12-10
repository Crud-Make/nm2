import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type Agente = components["schemas"]["Agente"];

// agentes criados de exemplo para o filtro "Agente" e o selo da conversa (spec 029, cenário 15)
export const AGENTE_TRABALHISTA = {
  id: "0199a1f0-0000-7000-8000-0000000000b1",
  nome: "Trabalhista",
};
export const AGENTE_LOCACAO = {
  id: "0199a1f0-0000-7000-8000-0000000000b2",
  nome: "Locação",
};
const AGENTE_ARQUIVADO = {
  id: "0199a1f0-0000-7000-8000-0000000000b3",
  nome: "Previdenciário",
};

const versao: Agente["publicada"] = {
  numero: 1,
  status: "publicada",
  instrucoes: "Instruções de exemplo",
  palavras: [],
  criadaEm: "2026-10-01T12:00:00Z",
  vetosPorTipo: [],
};

function agente(papel: Agente["papel"], extra: Partial<Agente> = {}): Agente {
  return {
    papel,
    ligado: true,
    versaoPublicada: 1,
    publicada: versao,
    palavrasDoNicho: [],
    ...extra,
  };
}

// o papel do sistema e o arquivado vêm junto, como na API; o filtro tira os dois
export const AGENTES_DO_MOCK: Agente[] = [
  agente("atendimento"),
  agente("criado", AGENTE_TRABALHISTA),
  agente("criado", AGENTE_LOCACAO),
  agente("criado", {
    ...AGENTE_ARQUIVADO,
    ligado: false,
    arquivadoEm: "2026-10-20T12:00:00Z",
  }),
];

export function handlersDeAgentes({ latencia }: { latencia: number }) {
  return [
    http.get("*/v1/agentes", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: AGENTES_DO_MOCK });
    }),
  ];
}
