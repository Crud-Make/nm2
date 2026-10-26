import { delay, http, HttpResponse } from "msw";

import type { Agente } from "../api/agentes";

interface Opcoes {
  agentes?: Agente[];
  latencia?: number;
}

// escritório novo: os dois papéis desligados, versão 1 (spec 018, cenário 26)
const PAPEIS_DE_EXEMPLO: Agente[] = [
  { papel: "atendimento", ligado: false, versaoPublicada: 1 },
  { papel: "operador", ligado: false, versaoPublicada: 1 },
];

function ligadoDoCorpo(corpo: unknown): boolean | undefined {
  return typeof corpo === "object" &&
    corpo !== null &&
    "ligado" in corpo &&
    typeof corpo.ligado === "boolean"
    ? corpo.ligado
    : undefined;
}

// cada chamada cria o próprio estado: testes não vazam um para o outro
export function criarHandlersDoAgente({ agentes = PAPEIS_DE_EXEMPLO, latencia = 0 }: Opcoes = {}) {
  const lista = agentes.map((agente) => ({ ...agente }));
  let fonteIds: string[] = [];
  return [
    http.get("*/v1/agentes/:papel/fontes-conhecimento", async () => {
      await delay(latencia);
      return HttpResponse.json({ fonteIds });
    }),
    http.put("*/v1/agentes/:papel/fontes-conhecimento", async ({ request }) => {
      await delay(latencia);
      const corpo: unknown = await request.json();
      if (
        typeof corpo === "object" &&
        corpo !== null &&
        "fonteIds" in corpo &&
        Array.isArray(corpo.fonteIds)
      ) {
        fonteIds = corpo.fonteIds.filter((id): id is string => typeof id === "string");
      }
      return HttpResponse.json({ fonteIds });
    }),
    http.get("*/v1/agentes", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: lista });
    }),
    http.put("*/v1/agentes/:papel/ligado", async ({ params, request }) => {
      await delay(latencia);
      const ligado = ligadoDoCorpo(await request.json());
      const alvo = lista.find((agente) => agente.papel === params.papel);
      if (ligado === undefined || alvo === undefined) {
        return HttpResponse.json({ status: 400, title: "pedido invalido" }, { status: 400 });
      }
      alvo.ligado = ligado;
      return HttpResponse.json(alvo);
    }),
  ];
}
