import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type Resumo = components["schemas"]["ResumoConversa"];

const MINUTO = 60_000;

// exemplo do modo mock; as outras conversas ainda não tiveram resposta automática
function resumosDeExemplo(): Map<string, Resumo> {
  return new Map([
    [
      "c-maria",
      {
        resumo:
          "Demitida sem justa causa em setembro, sem receber as verbas rescisórias. Quer saber o valor da ação antes de seguir.",
        compromissos: ["Enviar a carteira de trabalho e o termo de rescisão"],
        resumoEm: new Date(Date.now() - 4 * MINUTO).toISOString(),
      },
    ],
    [
      "c-joao",
      {
        resumo:
          "Inquilino com três aluguéis atrasados; o cliente quer entrar com a ação de despejo.",
        compromissos: [
          "Enviar o contrato de locação hoje",
          "Mandar os comprovantes de cobrança",
        ],
        resumoEm: new Date(Date.now() - 26 * MINUTO).toISOString(),
      },
    ],
  ]);
}

export function handlersDeResumo({ latencia = 0 }: { latencia?: number }) {
  const resumos = resumosDeExemplo();
  return [
    http.get("*/v1/conversas/:id/resumo", async ({ params }) => {
      await delay(latencia);
      return HttpResponse.json(
        resumos.get(String(params.id)) ?? { resumo: "", compromissos: [] },
      );
    }),
  ];
}
