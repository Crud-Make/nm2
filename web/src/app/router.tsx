import type { QueryClient } from "@tanstack/react-query";
import { createRoute, createRouter, lazyRouteComponent, redirect } from "@tanstack/react-router";

import { validarBusca } from "@/features/caixa-de-entrada";
import { validarBuscaDoChat } from "@/features/chat";
import { validarBuscaDoAgente } from "@/features/agente";

import { ErroDaRota } from "./erro-da-rota";
import { validarConexoes } from "./busca-de-conexoes";
import { agendar } from "./rota-agendar";
import { formularioPublico } from "./rota-formulario";
import { autenticada, convite, login, raiz } from "./rota-autenticada";
import { geradorUtm, track } from "./rota-captacao";
import { contatos } from "./rota-contatos";
import { rotasDoEmpresarial } from "./rotas-do-empresarial";
import { entrevistaPublica, rotasDeEntrevistas } from "./rotas-de-entrevistas";
import { rotasDoJuridico } from "./rotas-do-juridico";
import { rotasDoClickNM } from "./rotas-do-clicknm";
import { automacoes } from "./rota-automacoes";
import { treinar } from "./rota-treinar";
import { rotasDeConfiguracao } from "./rotas-de-configuracao";

const inicio = createRoute({
  getParentRoute: () => autenticada,
  path: "/",
  beforeLoad: () => {
    throw redirect({ to: "/caixa", search: { aba: "fila" } });
  },
});

const caixa = createRoute({
  getParentRoute: () => autenticada,
  path: "/caixa",
  validateSearch: validarBusca,
  component: lazyRouteComponent(() => import("./telas/caixa"), "RotaCaixa"),
});

// a volta do Google cai em /conexoes?conexao=ok ou ?conexao=erro (contrato, retornoGoogle)

const chat = createRoute({
  getParentRoute: () => autenticada,
  path: "/chat",
  validateSearch: validarBuscaDoChat,
  component: lazyRouteComponent(() => import("./telas/chat"), "RotaChat"),
});

const conexoes = createRoute({
  getParentRoute: () => autenticada,
  path: "/conexoes",
  validateSearch: validarConexoes,
  component: lazyRouteComponent(() => import("./telas/conexoes/conexoes"), "RotaConexoes"),
});

const agente = createRoute({
  getParentRoute: () => autenticada,
  path: "/agente",
  validateSearch: validarBuscaDoAgente,
  component: lazyRouteComponent(() => import("./telas/agente"), "RotaAgente"),
});

const conhecimento = createRoute({
  getParentRoute: () => autenticada,
  path: "/conhecimento",
  component: lazyRouteComponent(() => import("./telas/conhecimento"), "RotaConhecimento"),
});

const chaves = createRoute({
  getParentRoute: () => autenticada,
  path: "/chaves",
  // as chaves moraram em Conexões (Thiago, 13/12/2026: "o certo seria tudo lá em conexões")
  beforeLoad: () => {
    throw redirect({ to: "/conexoes", search: { aberto: "chaves" } });
  },
});

const avisos = createRoute({
  getParentRoute: () => autenticada,
  path: "/avisos",
  component: lazyRouteComponent(() => import("./telas/avisos"), "RotaAvisos"),
});

const funil = createRoute({
  getParentRoute: () => autenticada,
  path: "/funil-vendas",
  validateSearch: (busca: Record<string, unknown>): { contato?: string } => ({
    contato: typeof busca.contato === "string" && busca.contato !== "" ? busca.contato : undefined,
  }),
  component: lazyRouteComponent(() => import("./telas/funil"), "RotaDoFunil"),
});

const equipe = createRoute({
  getParentRoute: () => autenticada,
  path: "/equipe",
  component: lazyRouteComponent(() => import("./telas/equipe"), "RotaEquipe"),
});

const financeiro = createRoute({
  getParentRoute: () => autenticada,
  path: "/financeiro",
  validateSearch: (b: Record<string, unknown>): { parcela?: string; busca?: string } => ({
    parcela: typeof b.parcela === "string" && b.parcela !== "" ? b.parcela : undefined,
    busca: typeof b.busca === "string" && b.busca !== "" ? b.busca.slice(0, 100) : undefined,
  }),
  component: lazyRouteComponent(() => import("./telas/financeiro"), "RotaFinanceiro"),
});

const agenda = createRoute({
  getParentRoute: () => autenticada,
  path: "/agenda",
  validateSearch: validarConexoes,
  // a volta do Google pode ainda cair aqui: leva o resultado junto
  beforeLoad: ({ search }) => {
    if (search.conexao !== undefined) {
      throw redirect({ to: "/conexoes", search: { conexao: search.conexao } });
    }
  },
  component: lazyRouteComponent(() => import("./telas/agenda"), "RotaAgenda"),
});

export function criarRouter(queryClient: QueryClient) {
  return createRouter({
    routeTree: raiz.addChildren([
      login,
      convite,
      entrevistaPublica,
      agendar,
      formularioPublico,
      treinar,
      track,
      autenticada.addChildren([
        inicio,
        geradorUtm,
        caixa,
        contatos,
        funil,
        chat,
        conexoes,
        automacoes,
        ...rotasDeConfiguracao,
        agente,
        conhecimento,
        chaves,
        avisos,
        equipe,
        financeiro,
        agenda,
        ...rotasDoJuridico,
        ...rotasDoEmpresarial,
        ...rotasDeEntrevistas,
        ...rotasDoClickNM,
      ]),
    ]),
    context: { queryClient },
    defaultErrorComponent: ErroDaRota,
    // baixa a tela quando o mouse passa no link do menu, para o clique abrir na hora
    defaultPreload: "intent",
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof criarRouter>;
  }
}
