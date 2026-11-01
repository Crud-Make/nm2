import { http, HttpResponse } from "msw";

import type { Proposta } from "../api/propostas";

const ANA = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const QUANDO = "2026-11-01T14:30:00.000Z";

export const propostaDeExemplo: Proposta = {
  id: "0199a1f0-0000-7000-8000-0000000000a1",
  regra: "audiencia_sem_confirmacao",
  motivo: "Confirmar a audiência de 12/11 com o cliente",
  status: "aberta",
  ferramenta: "responder_cliente",
  clienteId: "0199a1f0-0000-7000-8000-0000000000d1",
  conversaId: "c-maria",
  criadaEm: "2026-11-01T14:00:00.000Z",
};

export const propostasDeExemplo: Proposta[] = [propostaDeExemplo];

export function criarHandlersDePropostas(propostas: Proposta[] = [], aoLer?: () => void) {
  const lista = propostas.map((item) => ({ ...item }));
  return [
    http.get("*/v1/propostas", ({ request }) => {
      aoLer?.();
      return HttpResponse.json({ itens: filtrar(lista, request) });
    }),
    http.post("*/v1/propostas/:id/aprovar", ({ params, request }) =>
      fechar(lista, String(params.id), request, "aprovada"),
    ),
    http.post("*/v1/propostas/:id/recusar", ({ params, request }) =>
      fechar(lista, String(params.id), request, "recusada"),
    ),
  ];
}

function filtrar(lista: Proposta[], request: Request) {
  const url = new URL(request.url);
  const status = url.searchParams.get("status") ?? "aberta";
  const conversaId = url.searchParams.get("conversaId");
  return lista.filter(
    (item) => item.status === status && (conversaId === null || item.conversaId === conversaId),
  );
}

async function fechar(
  lista: Proposta[],
  id: string,
  request: Request,
  status: "aprovada" | "recusada",
) {
  const atual = lista.find((item) => item.id === id);
  if (atual === undefined || atual.status !== "aberta") return conflito();
  if (status === "aprovada" && request.headers.get("Idempotency-Key") === null) {
    return HttpResponse.json({ status: 400, title: "faltou Idempotency-Key" }, { status: 400 });
  }
  const motivoRecusa = status === "recusada" ? await motivoDo(request) : undefined;
  const nova = { ...atual, status, decididaPor: ANA, decididaEm: QUANDO, motivoRecusa };
  lista[lista.indexOf(atual)] = nova;
  return HttpResponse.json(nova);
}

async function motivoDo(request: Request) {
  const corpo = (await request.json().catch(() => ({}))) as { motivo?: string };
  return corpo.motivo === undefined || corpo.motivo === "" ? undefined : corpo.motivo;
}

function conflito() {
  return HttpResponse.json({ status: 409, title: "proposta já decidida" }, { status: 409 });
}
