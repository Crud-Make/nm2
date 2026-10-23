import { http, HttpResponse } from "msw";

import type { components, operations } from "@/api/esquema";

type Agenda = operations["verAgenda"]["responses"][200]["content"]["application/json"];
type Reuniao = components["schemas"]["Reuniao"];

export const calendariosDeExemplo = [
  { id: "principal@escritorio.adv.br", nome: "Novaes Machado", principal: true },
  { id: "atendimento@group.calendar.google.com", nome: "Atendimento", principal: false },
];

export const reuniaoDeExemplo: Reuniao = {
  id: "0199a1f0-0000-7000-8000-0000000000r1",
  conversaId: "c-maria",
  inicio: "2026-10-30T17:00:00Z",
  fim: "2026-10-30T18:00:00Z",
  status: "marcada",
  marcadaPor: "ia",
  link: "https://calendar.google.com/calendar/event?eid=exemplo",
};

interface Opcoes {
  agenda?: Agenda;
  reunioes?: Record<string, Reuniao[]>;
}

// só na fronteira: responde como o contrato até as rotas do back existirem
export function criarHandlersDaAgenda({
  agenda = { status: "nao_conectada" },
  reunioes = {},
}: Opcoes = {}) {
  let estado = agenda;
  return [
    http.get("*/v1/agenda", () => HttpResponse.json(estado)),
    http.get("*/v1/agenda/calendarios", () =>
      estado.status === "conectada"
        ? HttpResponse.json({ itens: calendariosDeExemplo })
        : HttpResponse.json({ status: 409, title: "agenda não conectada" }, { status: 409 }),
    ),
    http.put("*/v1/agenda/calendario", async ({ request }) => {
      const corpo = (await request.json()) as { calendarioId?: string };
      const calendario = calendariosDeExemplo.find((c) => c.id === corpo.calendarioId);
      if (calendario === undefined) return new HttpResponse(null, { status: 400 });
      estado = {
        status: "conectada",
        calendarioId: calendario.id,
        calendarioNome: calendario.nome,
      };
      return new HttpResponse(null, { status: 204 });
    }),
    http.get("*/v1/conversas/:id/reunioes", ({ params }) =>
      HttpResponse.json({ itens: reunioes[String(params.id)] ?? [] }),
    ),
  ];
}
