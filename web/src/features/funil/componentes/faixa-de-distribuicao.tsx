import type { ColunaFunil } from "../api/funil";
import { tomDaColuna } from "../regras";

export function FaixaDeDistribuicao({ colunas }: { colunas: ColunaFunil[] }) {
  const total = Math.max(
    1,
    colunas.reduce((soma, coluna) => soma + coluna.total, 0),
  );
  return (
    <div className="space-y-1.5" aria-label="Distribuição do funil">
      <div className="flex h-1.5 gap-px overflow-hidden rounded-full bg-muted">
        {colunas.map((coluna, indice) =>
          coluna.total === 0 ? null : (
            <div
              key={coluna.etapa.id}
              title={`${coluna.etapa.rotulo}: ${coluna.total}`}
              style={{
                width: `${(coluna.total / total) * 100}%`,
                backgroundColor: tomDaColuna(indice),
              }}
            />
          ),
        )}
      </div>
      <Legenda colunas={colunas} />
    </div>
  );
}

function Legenda({ colunas }: { colunas: ColunaFunil[] }) {
  return (
    <div className="flex flex-wrap gap-x-4 gap-y-1">
      {colunas.map((coluna, indice) => (
        <span
          key={coluna.etapa.id}
          className="flex items-center gap-1.5 text-[11px] text-muted-foreground"
        >
          <span
            className="h-2 w-2 shrink-0 rounded-full"
            style={{ backgroundColor: tomDaColuna(indice) }}
          />
          {coluna.etapa.rotulo}
          <span className="font-medium text-foreground tabular-nums">{coluna.total}</span>
        </span>
      ))}
    </div>
  );
}
