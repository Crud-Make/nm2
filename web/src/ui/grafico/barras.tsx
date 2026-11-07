import { corDe, cortar, numero, type Fatia, type Formatar } from "./comum";

interface Props {
  titulo: string;
  dados: readonly Fatia[];
  formatar?: Formatar;
}

const LARGURA = 320;
const LINHA = 22;
const ROTULO = 100;
const VALOR = 56;
const AREA = LARGURA - ROTULO - VALOR;

// barras deitadas: o nome cabe à esquerda e o valor fica no fim da barra
export function Barras({ titulo, dados, formatar = numero }: Props) {
  const maximo = Math.max(0, ...dados.map((d) => d.valor));
  const altura = Math.max(dados.length, 1) * LINHA;
  return (
    <svg
      role="img"
      aria-label={titulo}
      viewBox={`0 0 ${LARGURA} ${altura}`}
      className="w-full max-w-[30rem] text-[11px]"
    >
      {dados.map((d, i) => (
        <Barra key={i} dado={d} indice={i} maximo={maximo} formatar={formatar} />
      ))}
    </svg>
  );
}

interface BarraProps {
  dado: Fatia;
  indice: number;
  maximo: number;
  formatar: Formatar;
}

function Barra({ dado, indice, maximo, formatar }: BarraProps) {
  const largura = maximo > 0 ? (Math.max(dado.valor, 0) / maximo) * AREA : 0;
  const y = indice * LINHA;
  return (
    <g>
      <text x={ROTULO - 6} y={y + 15} textAnchor="end" fill="var(--texto-2)">
        {cortar(dado.rotulo, 16)}
      </text>
      <rect
        x={ROTULO}
        y={y + 4}
        width={dado.valor > 0 ? Math.max(largura, 2) : 0}
        height={14}
        rx={2}
        fill={corDe(indice, dado.cor)}
      >
        <title>{`${dado.rotulo}: ${formatar(dado.valor)}`}</title>
      </rect>
      <text
        x={ROTULO + largura + 4}
        y={y + 15}
        fill="var(--muted-foreground)"
        className="tabular-nums"
      >
        {formatar(dado.valor)}
      </text>
    </g>
  );
}
