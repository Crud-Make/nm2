import type { QueryClient } from "@tanstack/react-query";
import { useState } from "react";
import {
  createRootRouteWithContext,
  createRoute,
  Outlet,
  redirect,
  useNavigate,
  useSearch,
} from "@tanstack/react-router";

import { useCanalDaTela } from "@/features/caixa-de-entrada";
import { AceitarConvite } from "@/features/equipe";
import { opcoesSessao, TelaDeLogin } from "@/features/login";

import { Layout } from "./layout";

// A raiz, o login e a rota autenticada ficam aqui para cada área ter o próprio arquivo de rotas
// (router.tsx, rotas-do-juridico.tsx) sem passar do limite de linhas.
export const VOLTA = "nm_volta";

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
    // quem abriu o app do celular (/treinar) volta para ele depois de entrar
    const aoEntrar = () => {
      const app = sessionStorage.getItem(VOLTA) === "/treinar";
      sessionStorage.removeItem(VOLTA);
      void navegar(app ? { to: "/treinar" } : { to: "/caixa", search: { aba: "fila" } });
    };
    return <TelaDeLogin aoEntrar={aoEntrar} />;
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

// pública: o token vem depois do # (nunca chega a servidor nem a log); o aceite já abre a sessão
export const convite = createRoute({
  getParentRoute: () => raiz,
  path: "/convite",
  component: function RotaConvite() {
    const navegar = useNavigate();
    const { queryClient } = convite.useRouteContext();
    // lê o token uma vez e o tira da URL (histórico, print de tela)
    const [token] = useState(() => {
      const lido = window.location.hash.slice(1);
      window.history.replaceState(null, "", window.location.pathname);
      return lido;
    });
    return (
      <AceitarConvite
        token={token}
        aoEntrar={(eu) => {
          queryClient.setQueryData(opcoesSessao.queryKey, eu);
          void navegar({ to: "/caixa", search: { aba: "fila" } });
        }}
      />
    );
  },
});
