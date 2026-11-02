import { createRoute } from "@tanstack/react-router";

import { TelaDeBI } from "@/features/bi";
import { TelaDeMarketing } from "@/features/marketing";

import { autenticada } from "./rota-autenticada";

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

export const rotasDoEmpresarial = [marketing, bi] as const;
