import { cn } from "cn";
import { useState, type RefObject } from "react";

import { useRankingDaSemana, type PeriodoDoRanking } from "../api/ranking";
import { BalaoDoRanking, useBalao } from "./balao-do-ranking";
import { Podio } from "./podio";
import "./ranking-em-podio.css";

const PERIODOS: { valor: PeriodoDoRanking; rotulo: string }[] = [
  { valor: "semana", rotulo: "Semana" },
  { valor: "mes", rotulo: "Mês" },
];

function Alternancia({
  periodo,
  aoTrocar,
}: {
  periodo: PeriodoDoRanking;
  aoTrocar: (p: PeriodoDoRanking) => void;
}) {
  return (
    <div role="group" aria-label="Período do ranking" className="flex rounded-md bg-muted p-0.5">
      {PERIODOS.map(({ valor, rotulo }) => (
        <button
          key={valor}
          type="button"
          aria-pressed={periodo === valor}
          onClick={() => aoTrocar(valor)}
          className={cn(
            "rounded px-1.5 text-[10px] leading-4 text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-[#0045d5] focus-visible:outline-none",
            periodo === valor && "bg-card font-medium text-foreground",
          )}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

function Esqueleto() {
  return (
    <div
      role="status"
      aria-label="Carregando os destaques"
      className="flex animate-pulse items-end gap-0.5 pt-3"
    >
      {["h-[72px]", "h-[88px]", "h-[64px]"].map((altura) => (
        <span key={altura} className={cn("flex-1 rounded-sm bg-muted", altura)} />
      ))}
    </div>
  );
}

function Erro({ aoTentar }: { aoTentar: () => void }) {
  return (
    <div
      role="alert"
      className="flex h-[88px] flex-col items-center justify-center gap-1 text-center"
    >
      <p className="text-[11px] text-destructive">Não deu para carregar os destaques.</p>
      <button
        type="button"
        onClick={aoTentar}
        className="text-[11px] font-medium text-[#0045d5] hover:underline [[data-tema=escuro]_&]:text-[#349dff]"
      >
        Tentar de novo
      </button>
    </div>
  );
}

interface CorpoProps {
  periodo: PeriodoDoRanking;
  botao: RefObject<HTMLButtonElement | null>;
  aberto: boolean;
  alternar: () => void;
}

function Corpo({ periodo, botao, aberto, alternar }: CorpoProps) {
  const consulta = useRankingDaSemana(periodo);
  if (consulta.isPending) return <Esqueleto />;
  if (consulta.isError) return <Erro aoTentar={() => void consulta.refetch()} />;
  const vazio = consulta.data.pessoas.length === 0;
  return (
    <>
      <button
        ref={botao}
        type="button"
        aria-haspopup="dialog"
        aria-expanded={aberto}
        aria-label={`Ver o ranking completo ${periodo === "semana" ? "da semana" : "do mês"}`}
        onClick={alternar}
        className={cn(
          "relative block w-full rounded-md focus-visible:ring-2 focus-visible:ring-[#0045d5] focus-visible:outline-none",
          consulta.isPlaceholderData && "opacity-60",
        )}
      >
        <Podio pessoas={consulta.data.pessoas} />
        {vazio && (
          <span className="absolute inset-x-0 top-[42px] text-center text-[11px] text-muted-foreground">
            Ninguém pontuou ainda
          </span>
        )}
      </button>
      {aberto && <BalaoDoRanking ranking={consulta.data} periodo={periodo} />}
    </>
  );
}

// spec 097, item 4: os três primeiros em pódio, pequeno, no canto do topo do painel; o clique abre a lista inteira
export function RankingEmPodio() {
  const [periodo, setPeriodo] = useState<PeriodoDoRanking>("semana");
  const { caixa, botao, aberto, alternar } = useBalao();
  return (
    <section
      ref={caixa}
      aria-label={periodo === "semana" ? "Pódio da semana" : "Pódio do mês"}
      className="relative w-[280px] rounded-xl border bg-card px-3 pt-1.5"
    >
      <div className="flex items-center justify-between">
        <p className="text-[11px] font-semibold tracking-wide text-[#001b7f] uppercase [[data-tema=escuro]_&]:text-[#9dd5fa]">
          Destaques
        </p>
        <Alternancia periodo={periodo} aoTrocar={setPeriodo} />
      </div>
      <Corpo periodo={periodo} botao={botao} aberto={aberto} alternar={alternar} />
    </section>
  );
}
