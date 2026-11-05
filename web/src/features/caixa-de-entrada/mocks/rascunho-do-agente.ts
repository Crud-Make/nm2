import { delay, http, HttpResponse } from "msw";

// no modo mock nenhuma conversa tem rascunho pendente: o modo assistido nasce desligado
export function handlersDeRascunho({ latencia = 0 }: { latencia?: number }) {
  return [
    http.get("*/v1/conversas/:id/rascunho-do-agente", async () => {
      await delay(latencia);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
