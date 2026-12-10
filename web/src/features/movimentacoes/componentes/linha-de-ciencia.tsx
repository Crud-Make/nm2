import { cn } from "cn";

import type { components } from "@/api/esquema";

import { useCiencia } from "../api/ciencia";
import { formatarCnj, horario } from "../formatacao";

type Movimentacao = components["schemas"]["Movimentacao"];

interface Props {
  item: Movimentacao;
  aberta: boolean;
  aoAbrir: (id: string) => void;
}

// a ciência é o gesto mais repetido da tela: alvo na borda da linha, como no NM ONE
export function LinhaDeCiencia({ item, aberta, aoAbrir }: Props) {
  const ciencia = useCiencia();
  const dada = item.ciencia !== undefined;
  return (
    <div
      className={cn(
        "flex items-start gap-2.5 border-b px-3.5 py-2.5 last:border-b-0 hover:bg-pairar",
        aberta && "bg-pairar",
      )}
    >
      {!dada && (
        <button
          type="button"
          aria-label="Dar ciência"
          title="Dar ciência — sai da fila"
          disabled={ciencia.isPending}
          onClick={() => ciencia.mutate({ id: item.id, dar: true })}
          className="mt-0.5 size-5 shrink-0 rounded-full border-2 border-muted-foreground/40 hover:border-sucesso focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-50"
        />
      )}
      <button
        type="button"
        onClick={() => aoAbrir(item.id)}
        aria-current={aberta}
        className="min-w-0 flex-1 text-left focus-visible:outline-none"
      >
        <span className="flex items-baseline gap-2">
          <span className="min-w-0 flex-1 truncate text-[13px] font-medium tabular-nums">
            {formatarCnj(item.numeroCnj)}
          </span>
          <time
            dateTime={item.recebidoEm}
            className="shrink-0 text-xs text-muted-foreground"
          >
            {horario(item.recebidoEm)}
          </time>
        </span>
        <span className="mt-0.5 block truncate text-xs text-muted-foreground">
          {[item.tribunal, item.cliente?.nome, item.assunto]
            .filter(Boolean)
            .join(" · ")}
        </span>
        {item.ciencia && (
          <span className="mt-0.5 block text-xs text-muted-foreground">
            Ciência de {item.ciencia.por.nome} em {horario(item.ciencia.em)}
          </span>
        )}
      </button>
      {dada && (
        <button
          type="button"
          disabled={ciencia.isPending}
          onClick={() => ciencia.mutate({ id: item.id, dar: false })}
          className="shrink-0 text-xs text-muted-foreground underline-offset-2 hover:text-foreground hover:underline disabled:opacity-50"
        >
          Desfazer
        </button>
      )}
      {ciencia.isError && (
        <span role="alert" className="shrink-0 text-xs text-destructive">
          Falhou
        </span>
      )}
    </div>
  );
}
