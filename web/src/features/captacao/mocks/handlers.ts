import { delay, http, HttpResponse } from "msw";

import type { FonteDeLead } from "../api/fontes";

interface Opcoes {
  fontes?: FonteDeLead[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

const fonteDeExemplo: FonteDeLead = {
  id: "5b1c7c52-0000-4000-8000-000000000001",
  nome: "Site do escritório (exemplo)",
  url: "http://localhost:8080/entrada/exemplo-exemplo-exemplo-exemplo-exemplo-0001",
  ativa: true,
  temSegredo: false,
  iaChama: true,
};

export function criarHandlersDeCaptacao({ fontes = [fonteDeExemplo], latencia = 0 }: Opcoes = {}) {
  let lista = [...fontes];
  const mudar = (id: string, parcial: Partial<FonteDeLead>) => {
    const atual = lista.find((f) => f.id === id);
    if (atual === undefined) return undefined;
    const nova = { ...atual, ...parcial };
    lista = lista.map((f) => (f.id === id ? nova : f));
    return nova;
  };
  return [
    http.get("*/v1/fontes-de-lead", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: lista });
    }),
    http.post("*/v1/fontes-de-lead", async ({ request }) => {
      await delay(latencia);
      const corpo = (await request.json()) as Partial<FonteDeLead>;
      const id = crypto.randomUUID();
      const nova: FonteDeLead = {
        ativa: true,
        iaChama: false,
        ...corpo,
        id,
        nome: corpo.nome ?? "",
        url: `http://localhost:8080/entrada/${id}${id}`,
        temSegredo: false,
      };
      lista = [nova, ...lista];
      return HttpResponse.json(nova, { status: 201 });
    }),
    ...handlersDaFonte(mudar, latencia),
  ];
}

type Mudar = (id: string, parcial: Partial<FonteDeLead>) => FonteDeLead | undefined;

function handlersDaFonte(mudar: Mudar, latencia: number) {
  return [
    http.patch("*/v1/fontes-de-lead/:id", async ({ params, request }) => {
      await delay(latencia);
      const nova = mudar(String(params.id), (await request.json()) as Partial<FonteDeLead>);
      return nova === undefined ? problema(404, "fonte nao encontrada") : HttpResponse.json(nova);
    }),
    http.post("*/v1/fontes-de-lead/:id/segredo", async ({ params }) => {
      await delay(latencia);
      mudar(String(params.id), { temSegredo: true });
      return HttpResponse.json({ segredo: "segredo-de-exemplo-0123456789abcdef" });
    }),
    http.delete("*/v1/fontes-de-lead/:id/segredo", async ({ params }) => {
      await delay(latencia);
      mudar(String(params.id), { temSegredo: false });
      return new HttpResponse(null, { status: 204 });
    }),
    http.get("*/v1/fontes-de-lead/:id/chegadas", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: [] });
    }),
  ];
}
