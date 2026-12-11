import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

import {
  etiquetaValida,
  MAXIMO_DE_ETIQUETAS,
  normalizarEtiquetas,
} from "../regras/etiquetas";
import { NUMEROS_WHATSAPP } from "./numeros";

const invalida = () =>
  HttpResponse.json(
    { status: 400, title: "etiquetas invalidas" },
    { status: 400 },
  );

function etiquetasDoCorpo(corpo: unknown): string[] | undefined {
  if (typeof corpo !== "object" || corpo === null || !("etiquetas" in corpo))
    return undefined;
  const { etiquetas } = corpo;
  if (!Array.isArray(etiquetas)) return undefined;
  const textos = etiquetas.filter((e): e is string => typeof e === "string");
  return textos.length === etiquetas.length ? textos : undefined;
}

// mesma regra do servidor: item fora da regra ou mais de 20 = 400; repetida entra uma vez
function definir(alvo: ConversaResumo, corpo: unknown) {
  const pedidas = etiquetasDoCorpo(corpo);
  if (pedidas === undefined || pedidas.length > MAXIMO_DE_ETIQUETAS)
    return invalida();
  if (!pedidas.every(etiquetaValida)) return invalida();
  alvo.etiquetas = normalizarEtiquetas(pedidas);
  return HttpResponse.json({ etiquetas: alvo.etiquetas });
}

function emUso(conversas: ConversaResumo[]): string[] {
  const todas = new Set(conversas.flatMap((c) => c.etiquetas));
  return [...todas].toSorted((a, b) => a.localeCompare(b, "pt-BR"));
}

interface Opcoes {
  conversas: ConversaResumo[];
  latencia: number;
}

// as etiquetas mudam a própria conversa do mock: a lista, a contagem e o seletor enxergam na hora
export function handlersDeEtiquetas({ conversas, latencia }: Opcoes) {
  return [
    http.put("*/v1/conversas/:id/etiquetas", async ({ params, request }) => {
      await delay(latencia);
      const alvo = conversas.find((c) => c.id === params.id);
      if (alvo === undefined) {
        return HttpResponse.json(
          { status: 404, title: "conversa nao encontrada" },
          { status: 404 },
        );
      }
      return definir(alvo, await request.json());
    }),
    http.get("*/v1/etiquetas", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: emUso(conversas) });
    }),
    http.get("*/v1/whatsapp/numeros", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: NUMEROS_WHATSAPP });
    }),
  ];
}
