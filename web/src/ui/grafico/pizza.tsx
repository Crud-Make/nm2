import { corDe, numero, partes, somar, type Fatia, type Formatar } from "./comum";
import { Legenda } from "./legenda";

interface Props {
  titulo: string;
  dados: readonly Fatia[];
  formatar?: Formatar;
}

const RAIO = 40;
const ESPESSURA = 18;
const VOLTA = 2 * Math.PI * RAIO;
const CIRCULO = { cx: 50, cy: 50, r: RAIO, fill: "none", strokeWidth: ESPESSURA };

// rosca feita com o traço do círculo: cada fatia é um pedaço do traço, começando no alto
export function Pizza({ titulo, dados, formatar = numero }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-4">
      <svg role="img" aria-label={titulo} viewBox="0 0 100 100" className="size-28 shrink-0">
        <circle {...CIRCULO} stroke="var(--muted)" />
        <Fatias dados={dados} formatar={formatar} />
        <text
          x={50}
          y={54}
          textAnchor="middle"
          fill="var(--foreground)"
          className="text-[13px] font-semibold tabular-nums"
        >
          {formatar(somar(dados))}
        </text>
      </svg>
      <Legenda dados={dados} formatar={formatar} />
    </div>
  );
}

function Fatias({ dados, formatar }: { dados: readonly Fatia[]; formatar: Formatar }) {
  const fatias = partes(dados, VOLTA);
  return dados.map((d, i) => {
    const { inicio, tamanho } = fatias[i] ?? { inicio: 0, tamanho: 0 };
    return (
      <circle
        key={i}
        {...CIRCULO}
        stroke={corDe(i, d.cor)}
        strokeDasharray={`${tamanho} ${VOLTA - tamanho}`}
        strokeDashoffset={-inicio}
        transform="rotate(-90 50 50)"
      >
        <title>{`${d.rotulo}: ${formatar(d.valor)}`}</title>
      </circle>
    );
  });
}
