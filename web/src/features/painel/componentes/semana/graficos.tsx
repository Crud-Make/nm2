import { useId, type CSSProperties } from "react";

import { diaDaSemana } from "./formato";

const W = 520;
const BASE = 104;
const TOPO = 14;

function xDoDia(i: number, n: number): number {
  return 22 + (i * (W - 44)) / Math.max(n - 1, 1);
}

function inicioDoTraco(de: number, atraso = 0): CSSProperties {
  return { ["--semana-de" as string]: de, animationDelay: `${atraso}ms` };
}

function Rotulos({ dias, hoje }: { dias: string[]; hoje: string }) {
  return dias.map((dia, i) => (
    <text
      key={dia}
      x={xDoDia(i, dias.length)}
      y={BASE + 16}
      textAnchor="middle"
      fontSize="11"
      fontWeight={dia === hoje ? 700 : 400}
      fill={dia === hoje ? "var(--tom-texto)" : "var(--s-texto-suave)"}
    >
      {diaDaSemana(dia)}
    </text>
  ));
}

export interface DiaDeAgenda {
  dia: string;
  audiencias: number;
  prazos: number;
}

interface BarraProps {
  x: number;
  valor: number;
  max: number;
  cor: string;
  atraso: number;
}

function Barra({ x, valor, max, cor, atraso }: BarraProps) {
  if (valor === 0) {
    return <rect x={x} y={BASE - 2} width={16} height={2} rx={1} fill="var(--s-trilho)" />;
  }
  const altura = (valor / max) * (BASE - TOPO);
  return (
    <rect
      x={x}
      y={BASE - altura}
      width={16}
      height={altura}
      rx={3}
      fill={cor}
      className="semana-cresce"
      style={{ animationDelay: `${atraso}ms` }}
    />
  );
}

function Coluna({ d, i, max, hoje }: { d: DiaDeAgenda; i: number; max: number; hoje: string }) {
  const x = xDoDia(i, 7);
  return (
    <g>
      {d.dia === hoje && (
        <rect
          x={x - 24}
          y={2}
          width={48}
          height={BASE + 22}
          rx={9}
          fill="var(--tom)"
          fillOpacity={0.35}
          className="semana-pulso"
        />
      )}
      <Barra x={x - 17} valor={d.audiencias} max={max} cor="var(--s-serie-1)" atraso={i * 60} />
      <Barra x={x + 1} valor={d.prazos} max={max} cor="var(--s-serie-2)" atraso={i * 60 + 30} />
    </g>
  );
}

export function BarrasDaSemana({ dias, hoje }: { dias: DiaDeAgenda[]; hoje: string }) {
  const max = Math.max(1, ...dias.map((d) => Math.max(d.audiencias, d.prazos)));
  const resumo = dias
    .map((d) => `${diaDaSemana(d.dia)}: ${d.audiencias} audiências e ${d.prazos} prazos`)
    .join("; ");
  return (
    <svg viewBox={`0 0 ${W} 128`} className="h-auto w-full" role="img" aria-label={resumo}>
      {dias.map((d, i) => (
        <Coluna key={d.dia} d={d} i={i} max={max} hoje={hoje} />
      ))}
      <Rotulos dias={dias.map((d) => d.dia)} hoje={hoje} />
    </svg>
  );
}

type Ponto = { x: number; y: number };

// curva suave (Catmull-Rom convertida em Bézier)
function curva(p: Ponto[]): string {
  let d = `M${p[0]?.x ?? 0},${p[0]?.y ?? 0}`;
  for (let i = 0; i < p.length - 1; i++) {
    const [a, b, c, e] = [p[i - 1] ?? p[i], p[i], p[i + 1], p[i + 2] ?? p[i + 1]];
    if (a === undefined || b === undefined || c === undefined || e === undefined) continue;
    const c1 = `${(b.x + (c.x - a.x) / 6).toFixed(1)},${Math.min(BASE, b.y + (c.y - a.y) / 6).toFixed(1)}`;
    const c2 = `${(c.x - (e.x - b.x) / 6).toFixed(1)},${Math.min(BASE, c.y - (e.y - b.y) / 6).toFixed(1)}`;
    d += ` C${c1} ${c2} ${c.x.toFixed(1)},${c.y.toFixed(1)}`;
  }
  return d;
}

function PontoDeHoje({ p }: { p: Ponto }) {
  return (
    <>
      <circle
        cx={p.x}
        cy={p.y}
        r="9"
        fill="var(--tom)"
        fillOpacity={0.3}
        className="semana-pulso"
      />
      <circle cx={p.x} cy={p.y} r="4" fill="var(--tom)" stroke="var(--card)" strokeWidth="2" />
    </>
  );
}

function Degrade({ id }: { id: string }) {
  return (
    <defs>
      <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="var(--tom)" stopOpacity="0.45" />
        <stop offset="100%" stopColor="var(--tom)" stopOpacity="0" />
      </linearGradient>
    </defs>
  );
}

function resumoDaArea(dias: string[], valores: number[]): string {
  return dias.map((d, i) => `${diaDaSemana(d)}: ${valores[i] ?? 0}`).join("; ");
}

interface AreaProps {
  valores: number[];
  dias: string[];
  hoje: string;
}

export function AreaDaSemana({ valores, dias, hoje }: AreaProps) {
  const id = useId();
  const max = Math.max(1, ...valores);
  const pontos = valores.map((v, i) => ({
    x: xDoDia(i, valores.length),
    y: BASE - (v / max) * (BASE - TOPO),
  }));
  const linha = curva(pontos);
  const [x0, x1] = [pontos[0]?.x ?? 0, pontos[pontos.length - 1]?.x ?? W];
  const pHoje = pontos[dias.indexOf(hoje)];
  return (
    <svg
      viewBox={`0 0 ${W} 128`}
      className="h-auto w-full"
      role="img"
      aria-label={`Comprovantes por dia. ${resumoDaArea(dias, valores)}`}
    >
      <Degrade id={id} />
      <line x1={x0} x2={x1} y1={BASE} y2={BASE} stroke="var(--s-trilho)" />
      <path
        d={`${linha} L${x1},${BASE} L${x0},${BASE} Z`}
        fill={`url(#${id})`}
        className="semana-cresce"
      />
      <path
        d={linha}
        fill="none"
        stroke="var(--tom)"
        strokeWidth="2.5"
        strokeLinecap="round"
        pathLength={1}
        strokeDasharray="1"
        className="semana-desenha"
        style={inicioDoTraco(1)}
      />
      {pHoje !== undefined && <PontoDeHoje p={pHoje} />}
      <Rotulos dias={dias} hoje={hoje} />
    </svg>
  );
}

export interface FatiaDaRosca {
  chave: string;
  rotulo: string;
  valor: number;
  cor: string;
}

const RR = 42;
const CR = 2 * Math.PI * RR;

function arcos(fatias: FatiaDaRosca[]) {
  const total = fatias.reduce((s, f) => s + f.valor, 0);
  let inicio = 0;
  return fatias.flatMap((f) => {
    const tam = total > 0 ? (f.valor / total) * CR : 0;
    const giro = (inicio / CR) * 360 - 90;
    inicio += tam;
    return f.valor > 0 ? [{ ...f, giro, visivel: Math.max(tam - 1.5, 0.5) }] : [];
  });
}

export function Rosca({ fatias, centro }: { fatias: FatiaDaRosca[]; centro: string }) {
  const rotulo = fatias.map((f) => `${f.rotulo}: ${f.valor}`).join("; ");
  return (
    <svg viewBox="0 0 110 110" className="size-[120px] shrink-0" role="img" aria-label={rotulo}>
      <circle cx="55" cy="55" r={RR} fill="none" stroke="var(--s-trilho)" strokeWidth="13" />
      {arcos(fatias).map((a, i) => (
        <circle
          key={a.chave}
          cx="55"
          cy="55"
          r={RR}
          fill="none"
          stroke={a.cor}
          strokeWidth="13"
          strokeDasharray={`${a.visivel} ${CR}`}
          transform={`rotate(${a.giro} 55 55)`}
          className="semana-desenha"
          style={inicioDoTraco(a.visivel, i * 90)}
        />
      ))}
      <text
        x="55"
        y="60"
        textAnchor="middle"
        fontSize="17"
        fontWeight="700"
        fill="var(--tom-texto)"
      >
        {centro}
      </text>
    </svg>
  );
}
