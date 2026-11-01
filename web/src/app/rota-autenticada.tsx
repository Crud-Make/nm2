import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRouteWithContext,
  createRoute,
  Outlet,
  redirect,
  useNavigate,
  useSearch,
} from "@tanstack/react-router";

import { useCanalDaTela } from "@/features/caixa-de-entrada";
import { opcoesSessao, TelaDeLogin } from "@/features/login";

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
  component: function RotaLogin() {
    const navegar = useNavigate();
    return <TelaDeLogin aoEntrar={() => void navegar({ to: "/caixa", search: { aba: "fila" } })} />;
  },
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
