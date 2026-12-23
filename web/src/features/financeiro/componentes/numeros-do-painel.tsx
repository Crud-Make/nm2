import type { PainelFinanceiro } from "../api/painel";
import { dinheiro } from "../formatacao";

function Numero({
  rotulo,
  valor,
  detalhe,
  alerta,
}: {
  rotulo: string;
  valor: number;
  detalhe?: string;
  alerta?: boolean;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5 px-3 py-2 sm:border-l sm:border-border sm:first:border-l-0">
      <dt className="text-xs text-muted-foreground">{rotulo}</dt>
      <dd
        className={
          alerta
            ? "text-xl leading-7 font-semibold text-destructive tabular-nums"
            : "text-xl leading-7 font-semibold tabular-nums"
        }
      >
        {dinheiro(valor)}
      </dd>
      {detalhe !== undefined && (
        <dd className="truncate text-xs text-muted-foreground" title={detalhe}>
          {detalhe}
        </dd>
      )}
    </div>
  );
}

function variacao(percentual: number | null): string | undefined {
  if (percentual === null) return undefined;
  const sinal = percentual > 0 ? "+" : "";
  return `${sinal}${percentual}% sobre o período anterior`;
}

export function NumerosDoPainel({ painel }: { painel: PainelFinanceiro }) {
  const clientes = painel.atrasadoClientes;
  const meta = painel.meta;
  return (
    <dl
      className={`grid grid-cols-2 rounded-md border ${meta === null ? "sm:grid-cols-4" : "sm:grid-cols-5"}`}
    >
      <Numero
        rotulo="Recebido"
        valor={painel.recebidoCentavos}
        detalhe={variacao(painel.variacaoPercentual)}
      />
      <Numero rotulo="Previsto" valor={painel.previstoCentavos} />
      <Numero rotulo="Próximos 7 dias" valor={painel.proximosSeteDiasCentavos} />
      <Numero
        rotulo="Atrasado"
        valor={painel.atrasadoCentavos}
        alerta={painel.atrasadoCentavos > 0}
        detalhe={
          clientes > 0 ? `${clientes} ${clientes === 1 ? "cliente" : "clientes"}` : undefined
        }
      />
      {meta !== null && (
        <Numero
          rotulo="Falta para a meta"
          valor={meta.faltaCentavos}
          detalhe={
            meta.faltaPorDiaUtilCentavos === null
              ? undefined
              : `cerca de ${dinheiro(meta.faltaPorDiaUtilCentavos)} por dia útil`
          }
        />
      )}
    </dl>
  );
}
