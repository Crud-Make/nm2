import { corDe, numero, partes, type Fatia, type Formatar } from "./comum";
import { Legenda } from "./legenda";

interface Props {
  titulo: string;
  dados: readonly Fatia[];
  formatar?: Formatar;
}

// uma barra só, dividida na proporção de cada parte (o "bateria" do ClickUp)
export function Bateria({ titulo, dados, formatar = numero }: Props) {
  const pedacos = partes(dados, 100);
  return (
    <div className="flex flex-col gap-3">
      <svg
        role="img"
        aria-label={titulo}
        viewBox="0 0 100 10"
        preserveAspectRatio="none"
        className="h-4 w-full rounded-sm"
      >
        <rect x={0} y={0} width={100} height={10} fill="var(--muted)" />
        {dados.map((d, i) => (
          <rect
            key={i}
            x={pedacos[i]?.inicio}
            y={0}
            width={pedacos[i]?.tamanho}
            height={10}
            fill={corDe(i, d.cor)}
          >
            <title>{`${d.rotulo}: ${formatar(d.valor)}`}</title>
          </rect>
        ))}
      </svg>
      <Legenda dados={dados} formatar={formatar} />
    </div>
  );
}
