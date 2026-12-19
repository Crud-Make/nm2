import { createRoute } from "@tanstack/react-router";

import { TelaGeral } from "@/features/configuracoes-gerais";
import { TelaDeCustos } from "@/features/custos";
import { TelaDeGastosDaIA } from "@/features/gastos-da-ia";
import { TelaDeListas } from "@/features/listas-da-plataforma";
import { TelaDeRespostasRapidas } from "@/features/respostas-rapidas";
import { TelaDeTemplates } from "@/features/templates";

import { autenticada } from "./rota-autenticada";

const templates = createRoute({
  getParentRoute: () => autenticada,
  path: "/templates",
  component: function RotaTemplates() {
    const { usuario } = templates.useRouteContext();
    return <TelaDeTemplates admin={usuario.papel === "admin"} />;
  },
});

// spec 059: a do escritório só o gestor ou o admin cria, edita e apaga
const respostasRapidas = createRoute({
  getParentRoute: () => autenticada,
  path: "/respostas-rapidas",
  component: function RotaRespostasRapidas() {
    const { usuario } = respostasRapidas.useRouteContext();
    return <TelaDeRespostasRapidas gestor={usuario.papel !== "atendente"} />;
  },
});

const geral = createRoute({
  getParentRoute: () => autenticada,
  path: "/configuracoes",
  component: TelaGeral,
});

// custos da plataforma: só o admin vê os valores
const custos = createRoute({
  getParentRoute: () => autenticada,
  path: "/custos",
  component: function RotaCustos() {
    const { usuario } = custos.useRouteContext();
    return <TelaDeCustos admin={usuario.papel === "admin"} />;
  },
});

// gastos da IA contra o teto do mês: a rota é de admin
const gastosDaIA = createRoute({
  getParentRoute: () => autenticada,
  path: "/gastos-da-ia",
  component: function RotaGastosDaIA() {
    const { usuario } = gastosDaIA.useRouteContext();
    return <TelaDeGastosDaIA admin={usuario.papel === "admin"} />;
  },
});

// listas da plataforma (NM ONE): só o admin ajusta
const listas = createRoute({
  getParentRoute: () => autenticada,
  path: "/listas",
  component: function RotaListas() {
    const { usuario } = listas.useRouteContext();
    return <TelaDeListas admin={usuario.papel === "admin"} />;
  },
});

export const rotasDeConfiguracao = [
  templates,
  gastosDaIA,
  respostasRapidas,
  geral,
  custos,
  listas,
] as const;
