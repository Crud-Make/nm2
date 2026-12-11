import { delay, http, HttpResponse } from "msw";

import type { Nota } from "@/api/tipos";

interface Opcoes {
  eu: { id: string; nome: string };
  latencia?: number;
}

function textoDoCorpo(corpo: unknown): string {
  return typeof corpo === "object" && corpo !== null && "texto" in corpo
    ? String(corpo.texto)
    : "";
}

// cada chamada cria o próprio estado: testes não vazam um para o outro
export function handlersDeNotas({ eu, latencia = 0 }: Opcoes) {
  const notas = new Map<string, Nota[]>();
  return [
    http.get("*/v1/conversas/:id/notas", async ({ params }) => {
      await delay(latencia);
      return HttpResponse.json({ itens: notas.get(String(params.id)) ?? [] });
    }),
    http.post("*/v1/conversas/:id/notas", async ({ params, request }) => {
      await delay(latencia);
      const texto = textoDoCorpo(await request.json());
      if (texto.trim() === "" || [...texto].length > 4096) {
        return HttpResponse.json(
          { status: 400, title: "texto inválido" },
          { status: 400 },
        );
      }
      const id = String(params.id);
      const nota: Nota = {
        id: crypto.randomUUID(),
        texto,
        autor: eu,
        criadaEm: new Date().toISOString(),
      };
      notas.set(id, [...(notas.get(id) ?? []), nota]);
      return HttpResponse.json(nota, { status: 201 });
    }),
  ];
}
