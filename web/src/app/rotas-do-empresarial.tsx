import { createRoute } from "@tanstack/react-router";

import { TelaDeBI } from "@/features/bi";
import { TelaDeMarketing } from "@/features/marketing";
import { MeuPainel } from "@/features/painel";

import { autenticada } from "./rota-autenticada";
import { useAmbiente } from "./use-ambiente";

const marketing = createRoute({
  getParentRoute: () => autenticada,
  path: "/marketing",
  component: function RotaMarketing() {
    const { usuario } = marketing.useRouteContext();
    return <TelaDeMarketing euId={usuario.id} admin={usuario.papel === "admin"} />;
  },
});

const bi = createRoute({
  getParentRoute: () => autenticada,
  path: "/bi",
  component: function RotaBI() {
    const navegar = bi.useNavigate();
    return (
      <TelaDeBI
        aoAbrirConversa={(conversa) =>
          void navegar({ to: "/caixa", search: { aba: "todas", conversa } })
        }
        aoAbrirCaixa={() => void navegar({ to: "/caixa", search: { aba: "fila" } })}
      />
    );
  },
});

const painel = createRoute({
  getParentRoute: () => autenticada,
  path: "/dashboard",
  component: function RotaDoPainel() {
    const { ambiente } = useAmbiente();
    const { usuario } = painel.useRouteContext();
    return <MeuPainel ambiente={ambiente} admin={usuario.papel === "admin"} />;
  },
});

export const rotasDoEmpresarial = [marketing, bi, painel] as const;
