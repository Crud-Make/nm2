import { createRoute } from "@tanstack/react-router";

import { TelaGeral } from "@/features/configuracoes-gerais";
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

export const rotasDeConfiguracao = [templates, respostasRapidas, geral] as const;
