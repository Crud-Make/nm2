import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRouteWithContext,
  createRoute,
  lazyRouteComponent,
  Outlet,
  redirect,
  useSearch,
} from "@tanstack/react-router";

import { useCanalDaTela } from "@/features/caixa-de-entrada";
import { opcoesSessao } from "@/features/login";

import { Layout } from "./layout";

// A raiz, o login e a rota autenticada ficam aqui para cada área ter o próprio arquivo de rotas
// (router.tsx, rotas-do-juridico.tsx) sem passar do limite de linhas.
export const raiz = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: Outlet,
});

export const login = createRoute({
  getParentRoute: () => raiz,
  path: "/login",
  beforeLoad: async ({ context }) => {
    if ((await context.queryClient.ensureQueryData(opcoesSessao)) !== null) {
      throw redirect({ to: "/caixa", search: { aba: "fila" } });
    }
  },
  component: lazyRouteComponent(() => import("./telas/login"), "RotaLogin"),
});

export const autenticada = createRoute({
  getParentRoute: () => raiz,
  id: "autenticada",
  beforeLoad: async ({ context }) => {
    const usuario = await context.queryClient.ensureQueryData(opcoesSessao);
    if (usuario === null) {
      throw redirect({ to: "/login" });
    }
    return { usuario };
  },
  component: function RotaAutenticada() {
    const { usuario } = autenticada.useRouteContext();
    const canal = useCanalDaTela(useSearch({ strict: false }));
    return (
      <Layout usuario={usuario} canal={canal}>
        <Outlet />
      </Layout>
    );
  },
});

// pública: o token vem depois do # (nunca chega a servidor nem a log); o aceite já abre a sessão
export const convite = createRoute({
  getParentRoute: () => raiz,
  path: "/convite",
  component: lazyRouteComponent(() => import("./telas/convite"), "RotaConvite"),
});
