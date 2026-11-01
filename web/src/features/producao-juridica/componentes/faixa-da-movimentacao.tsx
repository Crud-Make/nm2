import type { OrigemDaPeca } from "../origem";

// a peça nasce de uma movimentação: a pessoa só escolhe o modelo
export function FaixaDaMovimentacao({ origem }: { origem: OrigemDaPeca }) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-xl border border-canal-acento/35 bg-canal-acento-suave px-4 py-3">
      <span className="shrink-0 rounded-md bg-canal-acento px-2 py-0.5 text-[11px] font-medium text-canal-acento-texto">
        peça a partir de uma movimentação
      </span>
      <p className="min-w-0 text-sm">
        <span className="font-medium">{origem.assunto ?? "Movimentação"}</span>
        {origem.numero && (
          <span className="text-muted-foreground tabular-nums"> · {origem.numero}</span>
        )}
      </p>
      <p className="w-full text-xs text-muted-foreground sm:ml-auto sm:w-auto">
        Escolha o modelo abaixo — cliente e processo já vêm preenchidos.
      </p>
    </div>
  );
}
