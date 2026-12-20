import { cn } from "cn";

import { Esqueleto } from "@/ui/estado";

import { useCalculosRecentes, type CalculoResumo } from "../../api/planilha";
import { valorDoCalculo } from "../../formatacao";

type Props = { aberto: string | null; aoAbrir: (id: string) => void };

function quando(iso: string): string {
  return new Date(iso).toLocaleString("pt-BR", {
    timeZone: "America/Sao_Paulo",
    dateStyle: "short",
    timeStyle: "short",
  });
}

// os 10 últimos cálculos do escritório; abrir mostra o resultado gravado
export function CalculosRecentes({ aberto, aoAbrir }: Props) {
  const recentes = useCalculosRecentes();
  return (
    <section className="space-y-2">
      <h2 className="text-sm font-semibold">Cálculos recentes</h2>
      {recentes.isPending && (
        <div role="status" aria-label="Carregando os cálculos recentes" className="space-y-2">
          {[0, 1, 2].map((i) => (
            <Esqueleto key={i} className="h-10 w-full" />
          ))}
        </div>
      )}
      {recentes.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível carregar os cálculos recentes.{" "}
          <button type="button" className="underline" onClick={() => void recentes.refetch()}>
            Tentar de novo
          </button>
        </p>
      )}
      {recentes.data?.length === 0 && (
        <p className="text-xs text-muted-foreground">Nenhum cálculo feito ainda.</p>
      )}
      {recentes.data !== undefined && recentes.data.length > 0 && (
        <ul className="divide-y rounded-lg border">
          {recentes.data.map((c) => (
            <ItemRecente key={c.id} calculo={c} aberto={aberto === c.id} aoAbrir={aoAbrir} />
          ))}
        </ul>
      )}
    </section>
  );
}

type PropsDoItem = { calculo: CalculoResumo; aberto: boolean; aoAbrir: (id: string) => void };

function ItemRecente({ calculo: c, aberto, aoAbrir }: PropsDoItem) {
  return (
    <li>
      <button
        type="button"
        onClick={() => aoAbrir(c.id)}
        aria-current={aberto}
        className={cn(
          "flex w-full items-baseline justify-between gap-3 px-3 py-2 text-left hover:bg-pairar",
          aberto && "bg-canal-acento-suave",
        )}
      >
        <span className="min-w-0">
          <span className="block truncate text-sm">{c.titulo}</span>
          <span className="text-[11px] text-muted-foreground tabular-nums">
            {quando(c.criadoEm)}
            {c.origem === "caco" ? " · pelo Caco" : ""}
          </span>
        </span>
        {c.destaque != null && (
          <span className="shrink-0 text-sm font-medium tabular-nums">
            {valorDoCalculo(c.destaque.valor, c.destaque.tipo)}
          </span>
        )}
      </button>
    </li>
  );
}
