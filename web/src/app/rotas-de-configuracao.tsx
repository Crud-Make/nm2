import { createRoute, lazyRouteComponent } from "@tanstack/react-router";

import { autenticada } from "./rota-autenticada";

const templates = createRoute({
  getParentRoute: () => autenticada,
  path: "/templates",
  component: lazyRouteComponent(() => import("./telas/templates"), "RotaTemplates"),
});

// spec 059: a do escritório só o gestor ou o admin cria, edita e apaga
const respostasRapidas = createRoute({
  getParentRoute: () => autenticada,
  path: "/respostas-rapidas",
  component: lazyRouteComponent(() => import("./telas/respostas-rapidas"), "RotaRespostasRapidas"),
});

const geral = createRoute({
  getParentRoute: () => autenticada,
  path: "/configuracoes",
  component: lazyRouteComponent(() => import("@/features/configuracoes-gerais"), "TelaGeral"),
});

// custos da plataforma: só o admin vê os valores
const custos = createRoute({
  getParentRoute: () => autenticada,
  path: "/custos",
  component: lazyRouteComponent(() => import("./telas/custos"), "RotaCustos"),
});

// gastos da IA contra o teto do mês: a rota é de admin
const gastosDaIA = createRoute({
  getParentRoute: () => autenticada,
  path: "/gastos-da-ia",
  component: lazyRouteComponent(() => import("./telas/gastos-da-ia"), "RotaGastosDaIA"),
});

// listas da plataforma (NM ONE): só o admin ajusta
const listas = createRoute({
  getParentRoute: () => autenticada,
  path: "/listas",
  component: lazyRouteComponent(() => import("./telas/listas"), "RotaListas"),
});

export const rotasDeConfiguracao = [templates, gastosDaIA, respostasRapidas, geral, custos, listas] as const;
