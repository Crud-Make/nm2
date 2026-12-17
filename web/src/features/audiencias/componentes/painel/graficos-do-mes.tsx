import { useState, type ReactNode } from "react";

import { useRotuloDoTipo } from "../../api/audiencias";
import type { NumerosDoMes } from "../../api/numeros-do-mes";

const ALTURA = 96;

function Quadro(p: { titulo: string; children: ReactNode }) {
  return (
    <figure className="rounded-lg border border-(--agenda-linha) bg-(--agenda-coluna) p-3">
      <figcaption className="mb-2 text-xs font-semibold tracking-wide text-(--agenda-titulo) uppercase">
        {p.titulo}
      </figcaption>
      {p.children}
    </figure>
  );
}

function audiencias(n: number) {
  return `${n} audiência${n === 1 ? "" : "s"}`;
}

interface PropsDasBarras {
  porDia: NumerosDoMes["porDia"];
  maximo: number;
  foco?: number;
  aoFocar: (i?: number) => void;
}

function Barras({ porDia, maximo, foco, aoFocar }: PropsDasBarras) {
  const largura = 100 / Math.max(porDia.length, 1);
  return (
    <svg
      role="img"
      aria-label="Audiências por dia do mês"
      viewBox={`0 0 100 ${ALTURA}`}
      preserveAspectRatio="none"
      className="h-24 w-full"
      onMouseLeave={() => aoFocar(undefined)}
    >
      <line
        x1="0"
        x2="100"
        y1={ALTURA}
        y2={ALTURA}
        stroke="var(--agenda-linha)"
        strokeWidth="0.5"
      />
      {porDia.map((d, i) => {
        const h = (d.quantas / maximo) * (ALTURA - 4);
        return (
          <g key={d.dia} onMouseEnter={() => aoFocar(i)}>
            <rect x={i * largura} y="0" width={largura} height={ALTURA} fill="transparent" />
            <rect
              x={i * largura + largura * 0.15}
              y={ALTURA - h}
              width={largura * 0.7}
              height={h}
              rx="0.6"
              fill={foco === i ? "var(--agenda-barra-forte)" : "var(--agenda-barra)"}
            />
          </g>
        );
      })}
    </svg>
  );
}

// barras em pé, uma por dia; o valor aparece ao pairar e na tabela para leitor de tela
export function PorDia({ porDia }: { porDia: NumerosDoMes["porDia"] }) {
  const [foco, setFoco] = useState<number>();
  const maximo = Math.max(1, ...porDia.map((d) => d.quantas));
  const escolhido = foco === undefined ? undefined : porDia[foco];
  return (
    <Quadro titulo="Audiências por dia">
      <p className="h-4 text-[11px] text-(--agenda-suave) tabular-nums" aria-hidden>
        {escolhido === undefined
          ? `até ${audiencias(Math.max(0, ...porDia.map((d) => d.quantas)))} num dia`
          : `dia ${Number(escolhido.dia.slice(8))}: ${audiencias(escolhido.quantas)}`}
      </p>
      <Barras porDia={porDia} maximo={maximo} foco={foco} aoFocar={setFoco} />
      <div className="mt-1 flex justify-between text-[10px] text-(--agenda-suave) tabular-nums">
        <span>1</span>
        <span>{porDia.length}</span>
      </div>
      <table className="sr-only">
        <tbody>
          {porDia.map((d) => (
            <tr key={d.dia}>
              <th>{d.dia}</th>
              <td>{d.quantas}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </Quadro>
  );
}

// escala sequencial da paleta: Royal → Electric → Skyline → Ice (rules/telas.md)
const ESCALA = [
  "var(--agenda-barra)",
  "var(--agenda-barra-2)",
  "var(--agenda-barra-3)",
  "var(--agenda-barra-4)",
];

// barras deitadas por tipo, maior primeiro (a ordem vem da API)
export function PorTipo({ porTipo }: { porTipo: NumerosDoMes["porTipo"] }) {
  const tipo = useRotuloDoTipo();
  const maximo = Math.max(1, ...porTipo.map((t) => t.quantas));
  return (
    <Quadro titulo="Por tipo">
      {porTipo.length === 0 ? (
        <p className="py-6 text-center text-xs text-(--agenda-suave)">Nenhuma audiência no mês</p>
      ) : (
        <ul className="space-y-1.5">
          {porTipo.map((t, i) => (
            <li key={t.tipo} className="grid grid-cols-[7rem_1fr_2rem] items-center gap-2 text-xs">
              <span className="truncate text-(--agenda-cartao-texto)">{tipo(t.tipo)}</span>
              <span className="h-2.5 rounded-sm bg-(--agenda-barra-fundo)">
                <span
                  className="block h-full rounded-sm"
                  style={{
                    width: `${(t.quantas / maximo) * 100}%`,
                    background: ESCALA[Math.min(i, ESCALA.length - 1)],
                  }}
                />
              </span>
              <span className="text-right font-medium text-(--agenda-cartao-texto) tabular-nums">
                {t.quantas}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Quadro>
  );
}
