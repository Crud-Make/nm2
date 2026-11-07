import { corDe, numero, porcento, somar, type Fatia, type Formatar } from "./comum";

interface Props {
  dados: readonly Fatia[];
  formatar?: Formatar;
}

// a legenda da pizza e da bateria: cor, nome, valor e a parte do total
export function Legenda({ dados, formatar = numero }: Props) {
  const total = somar(dados);
  return (
    <ul className="flex min-w-0 flex-1 flex-col gap-1 text-xs">
      {dados.map((d, i) => (
        <li key={i} className="flex items-center gap-2">
          <span
            aria-hidden
            className="size-2 shrink-0 rounded-sm"
            style={{ background: corDe(i, d.cor) }}
          />
          <span className="min-w-0 flex-1 truncate text-texto-2">{d.rotulo}</span>
          <span className="text-foreground tabular-nums">{formatar(d.valor)}</span>
          <span className="w-9 text-right text-muted-foreground tabular-nums">
            {porcento(Math.max(d.valor, 0), total)}
          </span>
        </li>
      ))}
    </ul>
  );
}
