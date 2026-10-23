import { delay, http, HttpResponse } from "msw";

import type { Template } from "@/api/tipos";

import { variaveisDoTexto } from "../formatacao";
import { templatesDeExemplo } from "./templates";

interface Opcoes {
  templates?: Template[];
  latencia?: number;
}

interface Corpo {
  nome: string;
  idioma: string;
  categoria: Template["categoria"];
  texto: string;
  exemplos?: Record<string, string>;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

// sai "em análise", como na Meta
function novoTemplate(corpo: Corpo): Template {
  const { exemplos, ...resto } = corpo;
  return {
    ...resto,
    id: crypto.randomUUID(),
    situacao: "em_analise",
    variaveis: variaveisDoTexto(corpo.texto).map((nome) => ({ nome, exemplo: exemplos?.[nome] })),
  };
}

export function criarHandlersDeTemplates({
  templates = templatesDeExemplo,
  latencia = 0,
}: Opcoes = {}) {
  let lista = [...templates];
  return [
    http.get("*/v1/templates", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: lista });
    }),
    http.post("*/v1/templates", async ({ request }) => {
      await delay(latencia);
      const corpo = (await request.json()) as Corpo;
      if (lista.some((t) => t.nome === corpo.nome && t.idioma === corpo.idioma)) {
        return problema(422, "Já existe um template com este nome neste idioma");
      }
      const novo = novoTemplate(corpo);
      lista = [novo, ...lista];
      return HttpResponse.json(novo, { status: 201 });
    }),
    http.delete("*/v1/templates/:id", async ({ params }) => {
      await delay(latencia);
      if (!lista.some((t) => t.id === params.id)) return problema(404, "template nao encontrado");
      lista = lista.filter((t) => t.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
