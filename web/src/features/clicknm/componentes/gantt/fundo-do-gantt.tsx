import type { TarefaNaLista } from "../../api/tipos";
import { diaDaSemana, trechoDa } from "./escala";

export const ALTURA_DA_LINHA = 36;

interface Grade {
  inicio: number;
  dias: number;
  pxPorDia: number;
  hoje: number;
}

// fim de semana sombreado e a linha de hoje, atrás das barras
export function FundoDoGantt({ inicio, dias, pxPorDia, hoje, altura }: Grade & { altura: number }) {
  const fins = Array.from({ length: dias }, (_, i) => inicio + i).filter((d) => {
    const s = diaDaSemana(d);
    return s === 0 || s === 6;
  });
  const xHoje = (hoje - inicio) * pxPorDia;
  return (
    <svg
      aria-hidden="true"
      className="pointer-events-none absolute inset-0"
      width={dias * pxPorDia}
      height={altura}
    >
      {fins.map((d) => (
        <rect
          key={d}
          x={(d - inicio) * pxPorDia}
          width={pxPorDia}
          height={altura}
          className="fill-muted"
        />
      ))}
      {hoje >= inicio && hoje < inicio + dias && (
        <line
          data-hoje=""
          x1={xHoje + pxPorDia / 2}
          x2={xHoje + pxPorDia / 2}
          y2={altura}
          className="stroke-canal-acento"
          strokeWidth={2}
        />
      )}
    </svg>
  );
}

interface Seta {
  de: TarefaNaLista;
  para: TarefaNaLista;
  caminho: string;
}

// da ponta da tarefa que bloqueia ao começo da que espera, em degrau
function setasDe(tarefas: readonly TarefaNaLista[], g: Grade): Seta[] {
  const linha = new Map(tarefas.map((t, i) => [t.id, i]));
  const meio = (i: number) => i * ALTURA_DA_LINHA + ALTURA_DA_LINHA / 2;
  return tarefas.flatMap((para, i) =>
    (para.bloqueadaPor ?? []).flatMap((id) => {
      const j = linha.get(id);
      const de = j === undefined ? undefined : tarefas[j];
      const a = de && trechoDa(de);
      const b = trechoDa(para);
      if (j === undefined || de === undefined || a === undefined || b === undefined) return [];
      const x1 = (a.ate + 1 - g.inicio) * g.pxPorDia;
      const x2 = (b.de - g.inicio) * g.pxPorDia;
      const dobra = Math.max(x1 + 6, Math.min(x2 - 6, x1 + 12));
      return [{ de, para, caminho: `M${x1},${meio(j)} H${dobra} V${meio(i)} H${x2}` }];
    }),
  );
}

export function SetasDoGantt(p: Grade & { tarefas: readonly TarefaNaLista[] }) {
  const setas = setasDe(p.tarefas, p);
  if (setas.length === 0) return null;
  return (
    <svg
      className="pointer-events-none absolute inset-0 overflow-visible"
      width={p.dias * p.pxPorDia}
      height={p.tarefas.length * ALTURA_DA_LINHA}
    >
      <defs>
        <marker
          id="ponta-da-seta"
          viewBox="0 0 6 6"
          refX="5"
          refY="3"
          markerWidth="6"
          markerHeight="6"
          orient="auto"
        >
          <path d="M0,0 L6,3 L0,6 z" className="fill-muted-foreground" />
        </marker>
      </defs>
      {setas.map((s) => (
        <g
          key={`${s.de.id}-${s.para.id}`}
          role="img"
          aria-label={`${s.para.descricao} depende de ${s.de.descricao}`}
        >
          <path
            d={s.caminho}
            fill="none"
            className="stroke-muted-foreground"
            strokeWidth={1.25}
            markerEnd="url(#ponta-da-seta)"
          />
        </g>
      ))}
    </svg>
  );
}
