import { delay, http, HttpResponse } from "msw";

// materiais que o Atendimento consulta (spec 022): cada chamada cria a própria lista
export function criarHandlersDosMateriais({ latencia = 0 }: { latencia?: number } = {}) {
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
  ];
}
