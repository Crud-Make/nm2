import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";
import type { ConversaResumo } from "@/api/tipos";

type Consulta = components["schemas"]["Consulta"];
type Acao = NonNullable<Consulta["eventos"][number]["acao"]>;
export type Consultas = Map<string, Consulta[]>;

const HORA = 60 * 60 * 1000;
const ha = (horas: number) => new Date(Date.now() - horas * HORA).toISOString();

const BASE = { conversaId: "c-joao", origem: "agente", cobrancas: 0 } as const;

function consultaAberta(): Consulta {
  return {
    ...BASE,
    id: "q-joao-aberta",
    status: "aguardando_equipe",
    tipo: "agendamento",
    titulo: "Remarcar a reunião para sexta",
    situacao: "O cliente não pode ir na quinta e pediu sexta de manhã.",
    falta: "Saber se a sexta às 10:00 está livre na agenda do escritório.",
    falas: [
      {
        autor: "cliente",
        texto: "Quinta não consigo, pode ser sexta?",
        enviadaEm: ha(2),
      },
      {
        autor: "agente",
        texto: "Vou confirmar com a equipe e já te digo.",
        enviadaEm: ha(2),
      },
    ],
    abertaEm: ha(2),
    eventos: [{ tipo: "aberta", quem: "agente", criadoEm: ha(2) }],
  };
}

function consultaResolvida(): Consulta {
  return {
    ...BASE,
    id: "q-joao-antiga",
    status: "resolvida",
    tipo: "documento",
    titulo: "Aceitar o contrato em foto",
    situacao: "O cliente mandou o contrato fotografado.",
    falta: "Saber se a foto serve.",
    falas: [],
    abertaEm: ha(50),
    fechadaEm: ha(48),
    eventos: [
      { tipo: "aberta", quem: "agente", criadoEm: ha(50) },
      {
        tipo: "respondida",
        quem: "equipe",
        usuarioNome: "Dr. Paulo",
        acao: "resolvi",
        texto: "Serve, desde que dê para ler as assinaturas.",
        criadoEm: ha(48),
      },
    ],
  };
}

// exemplo do modo mock: o João tem uma consulta esperando a equipe e uma já resolvida
export function criarConsultas(): Consultas {
  return new Map([["c-joao", [consultaAberta(), consultaResolvida()]]]);
}

export function temConsultaAberta(
  consultas: Consultas,
  conversaId: string,
): boolean {
  return (consultas.get(conversaId) ?? []).some(
    (c) =>
      c.status === "aguardando_equipe" || c.status === "aguardando_cliente",
  );
}

const STATUS_DEPOIS: Record<Acao, Consulta["status"]> = {
  resolvi: "resolvida",
  preciso_do_cliente: "aguardando_cliente",
  assumir: "assumida",
};

function lerResposta(
  corpo: unknown,
): { acao: Acao; texto: string } | undefined {
  if (typeof corpo !== "object" || corpo === null) return undefined;
  if (
    !("acao" in corpo) ||
    !("texto" in corpo) ||
    typeof corpo.texto !== "string"
  )
    return undefined;
  const acao = Object.keys(STATUS_DEPOIS).find(
    (a): a is Acao => a === corpo.acao,
  );
  return acao === undefined ? undefined : { acao, texto: corpo.texto };
}

interface Opcoes {
  consultas: Consultas;
  conversas: ConversaResumo[];
  eu: { id: string; nome: string };
  latencia: number;
}

function responder(
  consulta: Consulta,
  { acao, texto }: { acao: Acao; texto: string },
  eu: Opcoes["eu"],
) {
  const agora = new Date().toISOString();
  consulta.status = STATUS_DEPOIS[acao];
  if (acao !== "preciso_do_cliente") consulta.fechadaEm = agora;
  consulta.eventos.push({
    tipo: "respondida",
    quem: "equipe",
    usuarioNome: eu.nome,
    acao,
    texto,
    criadoEm: agora,
  });
  return consulta;
}

export function handlersDeConsulta({
  consultas,
  conversas,
  eu,
  latencia,
}: Opcoes) {
  return [
    http.get("*/v1/conversas/:id/consultas", async ({ params }) => {
      await delay(latencia);
      return HttpResponse.json({
        itens: consultas.get(String(params.id)) ?? [],
      });
    }),
    http.post("*/v1/consultas/:id/responder", async ({ params, request }) => {
      await delay(latencia);
      const consulta = [...consultas.values()]
        .flat()
        .find((c) => c.id === params.id);
      if (consulta === undefined)
        return HttpResponse.json(
          { status: 404, title: "consulta nao encontrada" },
          { status: 404 },
        );
      if (consulta.status !== "aguardando_equipe")
        return HttpResponse.json(
          { status: 409, title: "consulta nao espera a equipe" },
          { status: 409 },
        );
      const resposta = lerResposta(await request.json());
      if (resposta === undefined)
        return HttpResponse.json(
          { status: 400, title: "resposta invalida" },
          { status: 400 },
        );
      const conversa = conversas.find((c) => c.id === consulta.conversaId);
      if (resposta.acao === "assumir" && conversa !== undefined)
        Object.assign(conversa, { atendimento: "humano", assumidaPor: eu });
      return HttpResponse.json(responder(consulta, resposta, eu));
    }),
  ];
}
