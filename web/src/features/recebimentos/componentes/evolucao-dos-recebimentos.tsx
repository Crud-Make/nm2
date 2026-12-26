import { dinheiro } from "../formatacao";
import type { Mes } from "../indicadores";

const ALTURA = 112;

function rotulo(mes: string): string {
  const [ano, m] = mes.split("-");
  return `${m}/${ano?.slice(2)}`;
}

export function EvolucaoDosRecebimentos({ meses }: { meses: readonly Mes[] }) {
  return (
    <section className="min-w-0 space-y-2 rounded-md border p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-sm font-semibold">
          Evolução dos recebimentos previstos
        </h2>
        <div className="flex gap-3 text-xs text-muted-foreground">
          <span className="flex items-center gap-1">
            <span className="size-2 rounded-sm bg-primary/40" /> Previsto
          </span>
          <span className="flex items-center gap-1">
            <span className="size-2 rounded-sm bg-primary" /> Recebido
          </span>
        </div>
      </div>
      {meses.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhum recebimento com data prevista ainda.
        </p>
      ) : (
        <Grafico meses={meses} />
      )}
    </section>
  );
}

function Grafico({ meses }: { meses: readonly Mes[] }) {
  const max = Math.max(1, ...meses.flatMap((m) => [m.previsto, m.recebido]));
  const largura = 100 / Math.max(1, meses.length);
  const h = (v: number) => (v / max) * (ALTURA - 4);
  return (
    <div>
      <svg
        viewBox={`0 0 100 ${ALTURA}`}
        preserveAspectRatio="none"
        className="w-full"
        style={{ height: ALTURA }}
        role="img"
        aria-label="Previsto e recebido por mês"
      >
        {meses.map((m, i) => (
          <g key={m.mes}>
            <title>{`${rotulo(m.mes)}: previsto ${dinheiro(m.previsto)}, recebido ${dinheiro(m.recebido)}`}</title>
            <rect
              x={i * largura + largura * 0.15}
              y={ALTURA - h(m.previsto)}
              width={largura * 0.35}
              height={h(m.previsto)}
              className="fill-primary/40"
            />
            <rect
              x={i * largura + largura * 0.5}
              y={ALTURA - h(m.recebido)}
              width={largura * 0.35}
              height={h(m.recebido)}
              className="fill-primary"
            />
          </g>
        ))}
      </svg>
      <div className="mt-1 flex text-[10px] text-muted-foreground">
        {meses.map((m) => (
          <span
            key={m.mes}
            className="flex-1 truncate text-center tabular-nums"
          >
            {rotulo(m.mes)}
          </span>
        ))}
      </div>
    </div>
  );
}
