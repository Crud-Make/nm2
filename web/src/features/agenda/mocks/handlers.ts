import { http, HttpResponse } from "msw";

import type { components, operations } from "@/api/esquema";

type Agenda = operations["verAgenda"]["responses"][200]["content"]["application/json"];
type Reuniao = components["schemas"]["Reuniao"];
type Config = components["schemas"]["ConfigAgendamento"];

export const configDeExemplo: Config = {
  endereco: "Rua das Flores, 100",
  nomeEscritorio: "Novaes Machado",
  diasSemana: [1, 2, 3, 4, 5],
  abre: "08:00",
  fecha: "17:00",
  pausaInicio: "12:00",
  pausaFim: "13:00",
  preferido: [{ de: "09:00", ate: "11:00" }],
  duracaoMin: 60,
  antecedenciaMin: 120,
  horizonteDias: 14,
  templateConfirmacao: null,
};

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
  statusAoSalvar?: number;
}

// só na fronteira: responde como o contrato até as rotas do back existirem
export function criarHandlersDaAgenda({
  agenda = { status: "nao_conectada" },
  reunioes = {},
  statusAoSalvar = 200,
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
    ...handlersDaConfig(statusAoSalvar),
    http.get("*/v1/conversas/:id/reunioes", ({ params }) =>
      HttpResponse.json({ itens: reunioes[String(params.id)] ?? [] }),
    ),
  ];
}

function handlersDaConfig(statusAoSalvar: number) {
  let config = configDeExemplo;
  return [
    http.get("*/v1/agenda/config", () => HttpResponse.json(config)),
    http.put("*/v1/agenda/config", async ({ request }) => {
      if (statusAoSalvar !== 200) {
        return HttpResponse.json(
          { status: statusAoSalvar, title: "negado" },
          { status: statusAoSalvar },
        );
      }
      config = (await request.json()) as Config;
      return HttpResponse.json(config);
    }),
  ];
}
