import { cn } from "cn";

interface Props<T> {
  rotulo: string;
  opcoes: { valor: T | undefined; texto: string; total?: number }[];
  valor: T | undefined;
  aoEscolher: (v: T | undefined) => void;
}

// botões de filtro com o escolhido marcado; o total, quando há, à direita do texto
export function Filtro<T extends string>({ rotulo, opcoes, valor, aoEscolher }: Props<T>) {
  return (
    <div role="group" aria-label={rotulo} className="flex flex-wrap gap-1">
      {opcoes.map((o) => (
        <button
          key={o.valor ?? "todos"}
          type="button"
          aria-pressed={valor === o.valor}
          onClick={() => aoEscolher(o.valor)}
          className={cn(
            "h-8 rounded-md border px-3 text-sm",
            valor === o.valor && "border-[#0045d5] bg-[#9dd5fa]/20 font-medium",
          )}
        >
          {o.texto}
          {o.total !== undefined && <span className="ml-1 tabular-nums">{o.total}</span>}
        </button>
      ))}
    </div>
  );
}
