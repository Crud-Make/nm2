import { corDe, numero, type Formatar, type Serie } from "./comum";

interface Props {
  titulo: string;
  series: readonly Serie[];
  formatar?: Formatar;
  // o texto do x no eixo e na dica (ex.: a data em dd/mm)
  rotuloDoX?: (x: string) => string;
}

const LARGURA = 320;
const ALTURA = 140;
const ESQUERDA = 36;
const BAIXO = 18;
const TOPO = 8;

interface Escala {
  xs: string[];
  maximo: number;
  posX: (x: string) => number;
  posY: (y: number) => number;
}

function escala(series: readonly Serie[]): Escala {
  const xs = [...new Set(series.flatMap((s) => s.pontos.map((p) => p.x)))];
  const maximo = Math.max(0, ...series.flatMap((s) => s.pontos.map((p) => p.y)));
  const passo = xs.length > 1 ? (LARGURA - ESQUERDA - 8) / (xs.length - 1) : 0;
  const altura = ALTURA - BAIXO - TOPO;
  return {
    xs,
    maximo,
    posX: (x) => ESQUERDA + Math.max(xs.indexOf(x), 0) * passo,
    posY: (y) => TOPO + altura - (maximo > 0 ? (y / maximo) * altura : 0),
  };
}

// o eixo x é o das séries, na ordem em que vêm; cada ponto tem a sua dica
export function Linhas({ titulo, series, formatar = numero, rotuloDoX = (x) => x }: Props) {
  const e = escala(series);
  return (
    <div className="flex flex-col gap-2">
      <svg
        role="img"
        aria-label={titulo}
        viewBox={`0 0 ${LARGURA} ${ALTURA}`}
        className="w-full max-w-[36rem] text-[10px]"
      >
        <Eixos escala={e} formatar={formatar} rotuloDoX={rotuloDoX} />
        {series.map((s, i) => (
          <g key={i} stroke={corDe(i, s.cor)} fill={corDe(i, s.cor)}>
            <polyline
              fill="none"
              strokeWidth={1.5}
              points={s.pontos.map((p) => `${e.posX(p.x)},${e.posY(p.y)}`).join(" ")}
            />
            {s.pontos.map((p) => (
              <circle key={p.x} cx={e.posX(p.x)} cy={e.posY(p.y)} r={2.5}>
                <title>{`${s.rotulo} em ${rotuloDoX(p.x)}: ${formatar(p.y)}`}</title>
              </circle>
            ))}
          </g>
        ))}
      </svg>
      {series.length > 1 && <LegendaDasLinhas series={series} />}
    </div>
  );
}

interface EixosProps {
  escala: Escala;
  formatar: Formatar;
  rotuloDoX: (x: string) => string;
}

// só a base, o zero, o maior e o primeiro e o último x: o resto está na dica de cada ponto
function Eixos({ escala: { xs, maximo, posX, posY }, formatar, rotuloDoX }: EixosProps) {
  const marcas = xs.length > 2 ? [xs[0] ?? "", xs[xs.length - 1] ?? ""] : xs;
  const texto = { textAnchor: "end", fill: "var(--muted-foreground)" } as const;
  return (
    <>
      <line x1={ESQUERDA} x2={LARGURA} y1={posY(0)} y2={posY(0)} stroke="var(--border)" />
      <text x={ESQUERDA - 4} y={posY(maximo) + 3} {...texto}>
        {formatar(maximo)}
      </text>
      <text x={ESQUERDA - 4} y={posY(0) + 3} {...texto}>
        {formatar(0)}
      </text>
      {marcas.map((x, i) => (
        <text
          key={x}
          x={posX(x)}
          y={ALTURA - 4}
          {...texto}
          textAnchor={i === 0 && marcas.length > 1 ? "start" : "end"}
        >
          {rotuloDoX(x)}
        </text>
      ))}
    </>
  );
}

function LegendaDasLinhas({ series }: { series: readonly Serie[] }) {
  return (
    <ul className="flex flex-wrap gap-3 text-xs text-texto-2">
      {series.map((s, i) => (
        <li key={i} className="flex items-center gap-1.5">
          <span aria-hidden className="h-0.5 w-3" style={{ background: corDe(i, s.cor) }} />
          {s.rotulo}
        </li>
      ))}
    </ul>
  );
}
