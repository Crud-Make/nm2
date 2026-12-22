import { createRoute, useNavigate } from "@tanstack/react-router";

import { TelaDeBI } from "@/features/bi";
import { TemplateDaConversa } from "@/features/caixa-de-entrada";
import { PainelPorContato } from "@/features/funil";
import { TelaDeMarketing } from "@/features/marketing";
import { ReunioesDeVenda } from "@/features/reuniao-de-venda";
import { MeuPainel } from "@/features/painel";

import { LigacoesDoContato } from "./ligacoes-do-contato";
import { slotsDoPainel } from "./slots-do-painel";
import { autenticada } from "./rota-autenticada";
import { useAmbiente } from "./use-ambiente";

const marketing = createRoute({
  getParentRoute: () => autenticada,
  path: "/marketing",
  component: function RotaMarketing() {
    const { usuario } = marketing.useRouteContext();
    return (
      <TelaDeMarketing
        euId={usuario.id}
        admin={usuario.papel === "admin"}
        painel={PainelDoIndicador}
      />
    );
  },
});

// marketing não importa funil: a rota junta o ranking ao painel do contato (spec 037-C)
function TemplateDoIndicador(p: { conversaId: string; aoFechar: () => void }) {
  const { usuario } = marketing.useRouteContext();
  return <TemplateDaConversa {...p} autorNome={usuario.nome} />;
}

function PainelDoIndicador(p: { contatoId: string; aoFechar: () => void }) {
  return (
    <PainelPorContato
      {...p}
      template={TemplateDoIndicador}
      ligacoes={LigacoesDoContato}
      reunioes={ReunioesDeVenda}
    />
  );
}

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
    const admin = usuario.papel === "admin";
    const navegar = useNavigate();
    // spec 096: o destino da pendência (/controladoria/<id>?aba=..., /tarefas?aberto=...) vai pelo router
    const abrir = (destino: string) => void navegar({ href: destino });
    return (
      <MeuPainel ambiente={ambiente} admin={admin} slots={slotsDoPainel(usuario.id, admin, abrir)} />
    );
  },
});

export const rotasDoEmpresarial = [marketing, bi, painel] as const;
