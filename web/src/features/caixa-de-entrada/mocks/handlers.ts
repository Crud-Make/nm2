import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

import { handlersDeAgentes } from "./agentes";
import {
  ABAS_DO_MOCK,
  combinaComAuxiliares,
  combinaComBusca,
  estaNaAba,
  handlerDeContagem,
} from "./busca";
import {
  type Consultas,
  criarConsultas,
  handlersDeConsulta,
  temConsultaAberta,
} from "./consultas";
import { handlersDeCpf } from "./cpf";
import { criarConversas, criarMensagens } from "./dados";
import { handlersDeEnvio } from "./envio";
import { handlersDeEtiquetas } from "./etiquetas";
import { handlersDeMidia } from "./midias";
import { handlersDeNotas } from "./notas";
import { handlersDeOptOut } from "./optout";
import { handlersDeResumo } from "./resumo";
import { handlersDeRascunho } from "./rascunho-do-agente";
import { handlersDeRetorno } from "./retorno";
import { handlersDeTemplate } from "./templates";

interface Opcoes {
  eu: { id: string; nome: string };
  latencia?: number;
}

const naoAchou = () =>
  HttpResponse.json(
    { status: 404, title: "conversa nao encontrada" },
    { status: 404 },
  );

// cursor do mock é só a posição; o da API é opaco, a tela nunca o interpreta
function paginar<T>(itens: T[], cursor: string | null, limite: number) {
  const inicio = cursor === null ? 0 : Number(cursor);
  const fim = inicio + limite;
  return {
    itens: itens.slice(inicio, fim),
    proximoCursor: fim < itens.length ? String(fim) : undefined,
  };
}

const filtroInvalido = () =>
  HttpResponse.json({ status: 400, title: "filtro invalido" }, { status: 400 });

// paradas: crítica primeiro, depois a mais fria (spec 015)
function ordemDeParada(a: ConversaResumo, b: ConversaResumo): number {
  const critica = (c: ConversaResumo) =>
    c.parada?.faixa === "critica" ? 0 : 1;
  return (
    critica(a) - critica(b) ||
    (a.parada?.desde ?? "").localeCompare(b.parada?.desde ?? "") ||
    a.id.localeCompare(b.id)
  );
}

// a Fila vem por quem espera há mais tempo; as outras abas, pela última mensagem (spec 012, itens 2 a 5)
function filtrar(
  conversas: ConversaResumo[],
  busca: URLSearchParams,
  euId: string,
  consultas: Consultas,
) {
  const aba = ABAS_DO_MOCK.find((a) => a === (busca.get("aba") ?? "todas"));
  if (aba === undefined) return undefined;
  const soComConsulta = busca.get("comConsulta") === "true";
  const filtradas = conversas
    .filter((c) => estaNaAba(c, aba, euId) && combinaComAuxiliares(c, busca))
    .filter((c) => combinaComBusca(c, busca.get("busca")))
    .filter((c) => !soComConsulta || temConsultaAberta(consultas, c.id));
  if (busca.get("parada") === "true") return filtradas.toSorted(ordemDeParada);
  if (aba === "fila")
    return filtradas.toSorted((a, b) =>
      (a.aguardandoDesde ?? "").localeCompare(b.aguardandoDesde ?? ""),
    );
  return filtradas.toSorted(
    (a, b) =>
      b.ultimaMensagemEm.localeCompare(a.ultimaMensagemEm) ||
      b.id.localeCompare(a.id),
  );
}

type Conversas = ConversaResumo[];
type Mensagens = ReturnType<typeof criarMensagens>;

function handlersDeLeitura(
  conversas: Conversas,
  mensagens: Mensagens,
  consultas: Consultas,
  { eu, latencia = 0 }: Opcoes,
) {
  return [
    http.get("*/v1/conversas", async ({ request }) => {
      await delay(latencia);
      const busca = new URL(request.url).searchParams;
      const lista = filtrar(conversas, busca, eu.id, consultas);
      if (lista === undefined) return filtroInvalido();
      return HttpResponse.json(paginar(lista, busca.get("cursor"), 30));
    }),
    // antes de :id, senão "contagem" casa como id
    handlerDeContagem(conversas, latencia, eu.id, (id) =>
      temConsultaAberta(consultas, id),
    ),
    http.get("*/v1/conversas/:id", async ({ params }) => {
      await delay(latencia);
      const alvo = conversas.find((c) => c.id === params.id);
      return alvo === undefined ? naoAchou() : HttpResponse.json(alvo);
    }),
    http.get("*/v1/conversas/:id/mensagens", async ({ params, request }) => {
      await delay(latencia);
      const lista = mensagens.get(String(params.id)) ?? [];
      return HttpResponse.json(
        paginar(lista, new URL(request.url).searchParams.get("antes"), 50),
      );
    }),
  ];
}

function assumidaPorOutro(nome: string) {
  return HttpResponse.json(
    { status: 409, title: `${nome} já assumiu esta conversa` },
    { status: 409 },
  );
}

function mudarAtendimento(
  alvo: ConversaResumo,
  atendimento: ConversaResumo["atendimento"],
  assumidaPor: ConversaResumo["assumidaPor"],
) {
  return Object.assign(alvo, {
    atendimento,
    assumidaPor,
    motivo: undefined,
    aguardandoDesde: undefined,
  });
}

function vistaAteDo(corpo: unknown): string {
  return typeof corpo === "object" && corpo !== null && "vistaAte" in corpo
    ? String(corpo.vistaAte)
    : "";
}

function handlersDeEscrita(conversas: Conversas, eu: Opcoes["eu"]) {
  const achar = (id: unknown) => conversas.find((c) => c.id === id);
  return [
    http.post("*/v1/conversas/:id/lida", async ({ params, request }) => {
      const alvo = achar(params.id);
      if (alvo === undefined) return naoAchou();
      if (alvo.ultimaMensagemEm <= vistaAteDo(await request.json()))
        alvo.naoLidas = 0;
      return HttpResponse.json({ naoLidas: alvo.naoLidas });
    }),
    http.post("*/v1/conversas/:id/assumir", ({ params }) => {
      const alvo = achar(params.id);
      if (alvo === undefined) return naoAchou();
      const dono = alvo.atendimento === "humano" ? alvo.assumidaPor : undefined;
      if (dono !== undefined && dono.id !== eu.id)
        return assumidaPorOutro(dono.nome);
      return HttpResponse.json(mudarAtendimento(alvo, "humano", eu));
    }),
    http.post("*/v1/conversas/:id/devolver", ({ params }) => {
      const alvo = achar(params.id);
      if (alvo === undefined) return naoAchou();
      return HttpResponse.json(mudarAtendimento(alvo, "ia", undefined));
    }),
  ];
}

const DIA = 24 * 60 * 60 * 1000;

// janela de 24 h contada da última mensagem: as conversas paradas há mais de um dia ficam fechadas
function abrirJanelas(conversas: Conversas): Conversas {
  return conversas.map((c) => ({
    ...c,
    janelaAbertaAte: new Date(
      Date.parse(c.ultimaMensagemEm) + DIA,
    ).toISOString(),
  }));
}

// cada chamada cria o próprio estado: testes não vazam um para o outro
export function criarHandlersDaCaixa({ eu, latencia = 0 }: Opcoes) {
  const conversas = abrirJanelas(criarConversas());
  const mensagens = criarMensagens();
  const consultas = criarConsultas();
  return [
    ...handlersDeEnvio({ conversas, mensagens, eu, latencia }),
    handlersDeTemplate({ conversas, mensagens, eu, latencia }),
    ...handlersDeOptOut(conversas),
    ...handlersDeLeitura(conversas, mensagens, consultas, { eu, latencia }),
    ...handlersDeEtiquetas({ conversas, latencia }),
    ...handlersDeCpf({ conversas, latencia }),
    ...handlersDeEscrita(conversas, eu),
    ...handlersDeMidia(),
    ...handlersDeNotas({ eu, latencia }),
    ...handlersDeResumo({ latencia }),
    ...handlersDeRetorno({ latencia }),
    ...handlersDeRascunho({ latencia }),
    ...handlersDeConsulta({ consultas, conversas, eu, latencia }),
    ...handlersDeAgentes({ latencia }),
  ];
}
