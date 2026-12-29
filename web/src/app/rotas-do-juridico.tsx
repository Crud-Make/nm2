import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { validarBuscaDeProcessos } from "@/features/processos";
import { validarOrigemDaPeca } from "@/features/producao-juridica";
import { validarBuscaDeTarefas } from "@/features/tarefas";

import { autenticada } from "./rota-autenticada";

// Rotas do Jurídico (menu "Jurídico"); cada tela migrada do NM ONE acrescenta a sua aqui.
const processos = createRoute({
  getParentRoute: () => autenticada,
  path: "/processos",
  validateSearch: validarBuscaDeProcessos,
  component: lazyRouteComponent(() => import("./telas/processos"), "RotaProcessos"),
});

const textoDaBusca = (valor: unknown) =>
  typeof valor === "string" && valor !== "" ? valor : undefined;

// ?contato=<id> abre a aba do cliente; sem ele, a tela do escritório.
// ?origem=<id> abre o pedido com a conversa ou análise de onde a minuta sai (spec 056, item 6)
const minutonm = createRoute({
  getParentRoute: () => autenticada,
  path: "/minutonm",
  validateSearch: (
    busca: Record<string, unknown>,
  ): { contato?: string; origem?: string } => ({
    contato: textoDaBusca(busca.contato),
    origem: textoDaBusca(busca.origem),
  }),
  component: lazyRouteComponent(() => import("./telas/minutonm"), "RotaMinutoNM"),
});

const editorDaMinuta = createRoute({
  getParentRoute: () => autenticada,
  path: "/minutas/$minutaId",
  component: lazyRouteComponent(() => import("./telas/editor-da-minuta"), "RotaEditorDaMinuta"),
});

const controladoria = createRoute({
  getParentRoute: () => autenticada,
  path: "/controladoria",
  component: lazyRouteComponent(() => import("./telas/controladoria"), "RotaControladoria"),
});

const pastaDoCliente = createRoute({
  getParentRoute: () => autenticada,
  path: "/controladoria/$id",
  // ?aba=barema|pendencias|... abre a pasta direto na aba (spec 096)
  validateSearch: (b: Record<string, unknown>): { aba?: string } => ({
    aba: typeof b.aba === "string" && b.aba !== "" ? b.aba : undefined,
  }),
  component: lazyRouteComponent(() => import("./telas/pasta-do-cliente"), "RotaPastaDoCliente"),
});

// /audiencias e /audiencias/$id (spec 033)
const audiencias = createRoute({
  getParentRoute: () => autenticada,
  path: "/audiencias",
  component: lazyRouteComponent(() => import("./telas/audiencias"), "RotaAudiencias"),
});

const audiencia = createRoute({
  getParentRoute: () => autenticada,
  path: "/audiencias/$id",
  component: lazyRouteComponent(() => import("./telas/audiencia"), "RotaAudiencia"),
});

const producao = createRoute({
  getParentRoute: () => autenticada,
  path: "/producao-juridica",
  // ?movimentacao&processo&cliente&assunto&numero: peça a partir de uma movimentação (034-D)
  validateSearch: validarOrigemDaPeca,
  component: lazyRouteComponent(() => import("./telas/producao"), "RotaProducao"),
});

const calculos = createRoute({
  getParentRoute: () => autenticada,
  path: "/calculos",
  component: lazyRouteComponent(() => import("@/features/calculos"), "TelaDeCalculos"),
});

// fora do menu, como no NM ONE (spec 038, critério 36)
const recebimentos = createRoute({
  getParentRoute: () => autenticada,
  path: "/recebimentos",
  component: lazyRouteComponent(() => import("@/features/recebimentos"), "TelaDeRecebimentos"),
});

// ?aberto=<id> abre a tarefa; os avisos da Central usam /tarefas?aberto=<id>
const tarefas = createRoute({
  getParentRoute: () => autenticada,
  path: "/tarefas",
  validateSearch: validarBuscaDeTarefas,
  component: lazyRouteComponent(() => import("./telas/tarefas"), "RotaTarefas"),
});

export const rotasDoJuridico = [
  processos,
  minutonm,
  editorDaMinuta,
  controladoria,
  pastaDoCliente,
  audiencias,
  audiencia,
  producao,
  calculos,
  recebimentos,
  tarefas,
] as const;
