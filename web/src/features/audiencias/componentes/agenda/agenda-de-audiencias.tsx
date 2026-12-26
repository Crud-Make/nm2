import { cn } from "cn";
import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAudiencias } from "../../api/audiencias";
import type { AudienciaDaLista } from "../../rotulos";
import { ListaPorDia } from "../lista-por-dia";
import { VistaDoMes } from "../vista-do-mes";
import { AgendaDaSemana } from "./agenda-da-semana";
import { GavetaDaAudiencia } from "./gaveta-da-audiencia";

const VISTAS = { semana: "Semana", mes: "Mês", lista: "Lista" } as const;
type Vista = keyof typeof VISTAS;
const ORDEM: Vista[] = ["semana", "mes", "lista"];

function Abas(p: { vista: Vista; aoMudar: (v: Vista) => void }) {
  return (
    <div
      role="tablist"
      aria-label="Vista da agenda"
      className="inline-flex rounded-lg bg-(--agenda-gelo) p-0.5"
    >
      {ORDEM.map((v) => (
        <button
          key={v}
          type="button"
          role="tab"
          aria-selected={p.vista === v}
          onClick={() => p.aoMudar(v)}
          className={cn(
            "h-7 rounded-md px-3 text-xs font-medium",
            p.vista === v
              ? "bg-(--agenda-destaque) text-(--agenda-destaque-texto)"
              : "text-(--agenda-suave) hover:text-(--agenda-cartao-texto)",
          )}
        >
          {VISTAS[v]}
        </button>
      ))}
    </div>
  );
}

// a vista "Lista": as próximas, sem filtros (spec 080, item 6)
function Lista({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const lista = useAudiencias({ proximas: true });
  if (lista.isPending) {
    return (
      <Carregando rotulo="Carregando audiências">
        <div className="space-y-1">
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <Esqueleto key={i} className="h-[38px] w-full" />
          ))}
        </div>
      </Carregando>
    );
  }
  if (lista.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as audiências. Confira a conexão e tente de novo."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  const { itens, total } = lista.data;
  if (itens.length === 0) {
    return <EstadoVazio titulo="Nenhuma audiência marcada daqui para frente" />;
  }
  return (
    <>
      <ListaPorDia itens={itens} aoAbrir={aoAbrir} />
      {total > itens.length && (
        <p className="text-xs text-muted-foreground">
          Mostrando as {itens.length} mais próximas de {total}.
        </p>
      )}
    </>
  );
}

interface Props {
  aoAbrirPagina: (id: string) => void;
  aoNovaEm: (dataHora: string) => void;
}

// spec 080, item 2: a agenda logo abaixo do painel, em semana, mês ou lista
export function AgendaDeAudiencias({ aoAbrirPagina, aoNovaEm }: Props) {
  const [vista, setVista] = useState<Vista>("semana");
  const [aberta, setAberta] = useState<AudienciaDaLista>();
  return (
    <section aria-label="Agenda" className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-sm font-semibold text-(--agenda-titulo)">Agenda</h2>
        <Abas vista={vista} aoMudar={setVista} />
      </div>
      {vista === "semana" && <AgendaDaSemana aoAbrir={setAberta} aoNovaEm={aoNovaEm} />}
      {vista === "mes" && <VistaDoMes aoAbrir={setAberta} aoNovaEm={aoNovaEm} />}
      {vista === "lista" && <Lista aoAbrir={aoAbrirPagina} />}
      {aberta !== undefined && (
        <GavetaDaAudiencia
          a={aberta}
          aoFechar={() => setAberta(undefined)}
          aoAbrirPagina={aoAbrirPagina}
        />
      )}
    </section>
  );
}
