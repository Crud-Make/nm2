import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type Retorno = components["schemas"]["Retorno"];

const DIA = 24 * 60 * 60 * 1000;

// exemplo do modo mock; as outras conversas não têm retorno agendado
function retornosDeExemplo(): Map<string, Retorno> {
  const agora = Date.now();
  return new Map([
    [
      "c-joao",
      {
        id: "r-joao",
        conversaId: "c-joao",
        motivo: "Confirmar se o cliente achou o contrato de locação",
        prometido: "Te chamo na segunda para ver se você achou o contrato.",
        paraQuando: new Date(agora + 3 * DIA).toISOString(),
        agendadoPor: "agente",
        criadoEm: new Date(agora - DIA).toISOString(),
      },
    ],
  ]);
}

const semRetorno = () =>
  HttpResponse.json(
    { status: 404, title: "sem retorno agendado" },
    { status: 404 },
  );

export function handlersDeRetorno({ latencia = 0 }: { latencia?: number }) {
  const retornos = retornosDeExemplo();
  return [
    http.get("*/v1/conversas/:id/retorno", async ({ params }) => {
      await delay(latencia);
      const retorno = retornos.get(String(params.id));
      return retorno === undefined
        ? new HttpResponse(null, { status: 204 })
        : HttpResponse.json(retorno);
    }),
    http.post(
      "*/v1/conversas/:id/retorno/cancelar",
      async ({ params, request }) => {
        await delay(latencia);
        const retorno = retornos.get(String(params.id));
        if (retorno === undefined) return semRetorno();
        const corpo = await request.json();
        const motivo =
          typeof corpo === "object" && corpo !== null && "motivo" in corpo;
        retornos.delete(String(params.id));
        return HttpResponse.json({
          ...retorno,
          canceladoEm: new Date().toISOString(),
          motivoCancelamento: motivo ? String(corpo.motivo) : "",
        });
      },
    ),
  ];
}
