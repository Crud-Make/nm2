import type { PontoDaSerie } from "../api/painel";
import { diaEMes, dinheiro } from "../formatacao";

const LARGURA = 600;
const ALTURA = 200;
const MARGEM = { topo: 12, base: 24, esquerda: 8, direita: 8 };

// escala do eixo y em centavos; o teto nunca é zero para não dividir por zero
function teto(serie: readonly PontoDaSerie[]): number {
  let maior = 0;
  for (const p of serie) maior = Math.max(maior, p.entrouCentavos, p.previstoCentavos);
  return maior > 0 ? maior : 1;
}

export function pontosDoGrafico(serie: readonly PontoDaSerie[]) {
  const max = teto(serie);
  const util = {
    l: LARGURA - MARGEM.esquerda - MARGEM.direita,
    a: ALTURA - MARGEM.topo - MARGEM.base,
  };
  const passo = serie.length > 1 ? util.l / (serie.length - 1) : 0;
  return serie.map((p, i) => ({
    x: MARGEM.esquerda + (serie.length > 1 ? i * passo : util.l / 2),
    entrou: MARGEM.topo + util.a * (1 - p.entrouCentavos / max),
    previsto: MARGEM.topo + util.a * (1 - p.previstoCentavos / max),
    p,
  }));
}

function caminho(xs: readonly { x: number; y: number }[]): string {
  return xs.map((c, i) => `${i === 0 ? "M" : "L"}${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(" ");
}

function Legenda() {
  return (
    <figcaption className="flex gap-4 text-xs text-muted-foreground">
      <span className="flex items-center gap-1.5">
        <span className="h-2 w-4 rounded-sm bg-primary" /> Entrou
      </span>
      <span className="flex items-center gap-1.5">
        <span className="w-4 border-t-2 border-dashed border-muted-foreground" /> Previsto
      </span>
    </figcaption>
  );
}

function tracados(pts: readonly Coordenada[], base: number) {
  const entrou = caminho(pts.map((c) => ({ x: c.x, y: c.entrou })));
  const previsto = caminho(pts.map((c) => ({ x: c.x, y: c.previsto })));
  const primeiro = pts[0];
  const ultimo = pts[pts.length - 1];
  const area =
    primeiro && ultimo
      ? `${entrou} L${ultimo.x.toFixed(1)},${base} L${primeiro.x.toFixed(1)},${base} Z`
      : "";
  return { entrou, previsto, area };
}

type Coordenada = ReturnType<typeof pontosDoGrafico>[number];

function Marca({ c }: { c: Coordenada }) {
  return (
    <g>
      <circle cx={c.x} cy={c.entrou} r={3.5} className="fill-primary">
        <title>
          {diaEMes(c.p.inicio)}: entrou {dinheiro(c.p.entrouCentavos)} de{" "}
          {dinheiro(c.p.previstoCentavos)}
        </title>
      </circle>
      <text
        x={c.x}
        y={ALTURA - 6}
        textAnchor="middle"
        className="fill-muted-foreground text-[11px]"
      >
        {diaEMes(c.p.inicio)}
      </text>
    </g>
  );
}

// entrou (área) contra previsto (tracejado): a distância é a inadimplência (GraficoDesempenho.tsx:16-22 do NM ONE)
export function GraficoDeDesempenho({ serie }: { serie: readonly PontoDaSerie[] }) {
  const ordenada = [...serie].sort((a, b) => (a.inicio < b.inicio ? -1 : 1));
  const pts = pontosDoGrafico(ordenada);
  const base = ALTURA - MARGEM.base;
  const { entrou, previsto, area } = tracados(pts, base);
  return (
    <figure className="flex flex-col gap-1">
      <Legenda />
      <svg
        viewBox={`0 0 ${LARGURA} ${ALTURA}`}
        className="h-32 w-full"
        role="img"
        aria-label="Entrou e previsto por período"
      >
        <line
          x1={MARGEM.esquerda}
          x2={LARGURA - MARGEM.direita}
          y1={base}
          y2={base}
          className="stroke-border"
        />
        <path d={area} className="fill-primary/15" />
        <path d={entrou} className="fill-none stroke-primary" strokeWidth={2.5} />
        <path
          d={previsto}
          className="fill-none stroke-muted-foreground"
          strokeWidth={1.5}
          strokeDasharray="5 5"
        />
        {pts.map((c) => (
          <Marca key={c.p.inicio} c={c} />
        ))}
      </svg>
    </figure>
  );
}
