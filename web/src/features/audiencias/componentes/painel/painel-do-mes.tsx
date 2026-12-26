import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useNumerosDoMes } from "../../api/numeros-do-mes";
import { proximoMes, rotuloDoMes } from "../../datas";
import { CartoesDoMes } from "./cartoes-do-mes";
import { PorDia, PorTipo } from "./graficos-do-mes";

const SETA =
  "h-7 w-7 rounded-md text-base text-(--agenda-marinho-texto) hover:bg-white/10 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none";

function Topo(p: { mes: string; aoMudar: (mes: string) => void }) {
  return (
    <div className="flex h-9 items-center justify-between gap-2 rounded-lg bg-(--agenda-marinho) px-3">
      <h2 className="text-sm font-semibold text-(--agenda-marinho-texto) first-letter:uppercase">
        {rotuloDoMes(p.mes)}
      </h2>
      <div className="flex items-center gap-1">
        <button
          type="button"
          aria-label="Mês anterior do painel"
          className={SETA}
          onClick={() => p.aoMudar(proximoMes(p.mes, -1))}
        >
          ‹
        </button>
        <button
          type="button"
          aria-label="Próximo mês do painel"
          className={SETA}
          onClick={() => p.aoMudar(proximoMes(p.mes, 1))}
        >
          ›
        </button>
      </div>
    </div>
  );
}

function EsqueletoDoPainel() {
  return (
    <Carregando rotulo="Carregando os números do mês">
      <div className="space-y-2">
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {[0, 1, 2, 3, 4, 5, 6, 7].map((i) => (
            <Esqueleto key={i} className="h-[56px]" />
          ))}
        </div>
        <div className="grid gap-2 md:grid-cols-2">
          <Esqueleto className="h-[120px]" />
          <Esqueleto className="h-[120px]" />
        </div>
      </div>
    </Carregando>
  );
}

function Numeros({ mes }: { mes: string }) {
  const numeros = useNumerosDoMes(mes);
  if (numeros.isPending) return <EsqueletoDoPainel />;
  if (numeros.isError) {
    return (
      <div className="rounded-lg border border-(--agenda-linha)">
        <EstadoErro
          mensagem="Não foi possível carregar os números do mês. Confira a conexão e tente de novo."
          aoTentar={() => void numeros.refetch()}
        />
      </div>
    );
  }
  const n = numeros.data;
  return (
    <div className="space-y-2">
      {n.total === 0 && n.realizadas === 0 && (
        <p className="text-sm text-(--agenda-suave)">Nenhuma audiência marcada neste mês.</p>
      )}
      <CartoesDoMes numeros={n} />
      <div className="grid gap-2 md:grid-cols-2">
        <PorDia porDia={n.porDia} />
        <PorTipo porTipo={n.porTipo} />
      </div>
    </div>
  );
}

// spec 080, item 1: o painel do mês no topo de /audiencias
export function PainelDoMes(p: { mes: string; aoMudar: (mes: string) => void }) {
  return (
    <section aria-label="Painel do mês" className="space-y-2">
      <Topo mes={p.mes} aoMudar={p.aoMudar} />
      <Numeros mes={p.mes} />
    </section>
  );
}
