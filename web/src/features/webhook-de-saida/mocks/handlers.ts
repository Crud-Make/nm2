import { delay, http, HttpResponse } from "msw";

import type { DestinoWebhook, EntregaWebhook, NovoDestino } from "../api/destinos";

interface Opcoes {
  destinos?: DestinoWebhook[];
  entregas?: EntregaWebhook[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "content-type": "application/problem+json" } },
  );

const destinoDeExemplo: DestinoWebhook = {
  id: "7d2f1a10-0000-4000-8000-000000000001",
  nome: "Planilha do escritório (exemplo)",
  url: "https://hooks.exemplo.com/nm",
  eventos: ["lead.recebido"],
  ativo: true,
};

// só o modo mock e os testes; a URL https://recusada.exemplo devolve 422 como o servidor
export function criarHandlersDeWebhookDeSaida(o: Opcoes = {}) {
  const latencia = o.latencia ?? 0;
  const estado = { lista: [...(o.destinos ?? [destinoDeExemplo])] };
  return [...handlersDoCadastro(estado, latencia), ...handlersDasAcoes(o.entregas ?? [], latencia)];
}

function handlersDoCadastro(estado: { lista: DestinoWebhook[] }, latencia: number) {
  return [
    http.get("*/v1/destinos-webhook", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: estado.lista });
    }),
    http.post("*/v1/destinos-webhook", async ({ request }) => {
      await delay(latencia);
      const corpo = (await request.json()) as NovoDestino;
      if (!corpo.url.startsWith("https://") || corpo.url.includes("recusada")) {
        return problema(422, "URL recusada: use https e um endereço público");
      }
      const novo: DestinoWebhook = { id: crypto.randomUUID(), ativo: true, ...corpo };
      estado.lista = [...estado.lista, novo];
      return HttpResponse.json({ ...novo, segredo: "exemplo-segredo-0000" }, { status: 201 });
    }),
    http.patch("*/v1/destinos-webhook/:id", async ({ params, request }) => {
      const atual = estado.lista.find((d) => d.id === params.id);
      if (atual === undefined) return problema(404, "Destino não encontrado");
      const novo = { ...atual, ...((await request.json()) as Partial<DestinoWebhook>) };
      estado.lista = estado.lista.map((d) => (d.id === novo.id ? novo : d));
      return HttpResponse.json(novo);
    }),
    http.delete("*/v1/destinos-webhook/:id", ({ params }) => {
      estado.lista = estado.lista.filter((d) => d.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}

function handlersDasAcoes(entregas: EntregaWebhook[], latencia: number) {
  return [
    http.post("*/v1/destinos-webhook/:id/testar", async () => {
      await delay(latencia);
      return HttpResponse.json({ ok: true, statusHttp: 200, duracaoMs: 184 });
    }),
    http.post("*/v1/destinos-webhook/:id/segredo", () =>
      HttpResponse.json({ segredo: "exemplo-segredo-novo-0000" }),
    ),
    http.get("*/v1/destinos-webhook/:id/entregas", ({ request }) => {
      const pagina = new URL(request.url).searchParams.get("cursor") === "2" ? 1 : 0;
      const itens = entregas.slice(pagina * 20, pagina * 20 + 20);
      const proximoCursor = pagina === 0 && entregas.length > 20 ? "2" : undefined;
      return HttpResponse.json({ itens, proximoCursor });
    }),
    http.post("*/v1/entregas-webhook/:id/reenviar", ({ params }) => {
      const entrega = entregas.find((e) => e.id === params.id);
      if (entrega === undefined) return problema(404, "Entrega não encontrada");
      return HttpResponse.json({ ...entrega, status: "pendente" }, { status: 202 });
    }),
  ];
}
