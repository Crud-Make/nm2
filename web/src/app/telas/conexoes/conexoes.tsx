import { getRouteApi, lazyRouteComponent } from "@tanstack/react-router";
import { Suspense, type ReactNode } from "react";

import { TelaDeConexoes } from "@/features/conexoes";
import { Carregando, Esqueleto } from "@/ui/estado";

import type { BuscaDeConexoes } from "../../busca-de-conexoes";

const rota = getRouteApi("/autenticada/conexoes");

// cada parte só baixa quando a linha dela abre
const Movimentacoes = lazyRouteComponent(
  () => import("./conexoes-movimentacoes"),
  "MovimentacoesDeConexoes",
);
const TelaDaAgenda = lazyRouteComponent(() => import("./conexoes-agenda"), "TelaDaAgenda");
const TelaDeFontes = lazyRouteComponent(() => import("./conexoes-leads"), "TelaDeFontes");
const TelaDeDestinos = lazyRouteComponent(
  () => import("@/features/webhook-de-saida"),
  "TelaDeDestinos",
);
const TelaDeAutomacoes = lazyRouteComponent(
  () => import("@/features/automacoes"),
  "TelaDeAutomacoes",
);
const TelaDeChaves = lazyRouteComponent(() => import("@/features/chaves"), "TelaDeChaves");
const TelaDoHistorico = lazyRouteComponent(() => import("@/features/historico"), "TelaDoHistorico");

// sem este Suspense a página inteira some enquanto a parte baixa
function Parte({ children }: { children: ReactNode }) {
  return (
    <Suspense
      fallback={
        <Carregando rotulo="Carregando">
          <Esqueleto className="h-40" />
        </Carregando>
      }
    >
      {children}
    </Suspense>
  );
}

export function RotaConexoes() {
  const busca = rota.useSearch();
  const { usuario } = rota.useRouteContext();
  const navegar = rota.useNavigate();
  const admin = usuario.papel === "admin";
  const mudar = (mudanca: Partial<BuscaDeConexoes>) =>
    void navegar({ search: (atual) => ({ ...atual, ...mudanca }) });
  return (
    <TelaDeConexoes
      admin={admin}
      aberto={busca.conexao === undefined ? busca.aberto : "google_agenda"}
      aoAbrir={(aberto) => mudar({ aberto })}
      gmail={busca.gmail}
      drive={busca.drive}
      movimentacoes={<Parte><Movimentacoes busca={busca} mudar={mudar} /></Parte>}
      agenda={<Parte><TelaDaAgenda conexao={busca.conexao} admin={admin} /></Parte>}
      leads={<Parte><TelaDeFontes admin={admin} /></Parte>}
      avisar={<Parte><TelaDeDestinos /></Parte>}
      automacoes={<Parte><TelaDeAutomacoes /></Parte>}
      chaves={usuario.donoPlataforma === true ? <Parte><TelaDeChaves embutida /></Parte> : undefined}
      historico={admin ? <Parte><TelaDoHistorico /></Parte> : undefined}
    />
  );
}
