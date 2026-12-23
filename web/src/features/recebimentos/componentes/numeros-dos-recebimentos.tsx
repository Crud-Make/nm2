import { dinheiro } from "../formatacao";
import type { Indicadores } from "../indicadores";

function Numero(p: { rotulo: string; valor: string; alerta?: boolean }) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5 border-border px-2.5 py-1.5 lg:border-l lg:first:border-l-0">
      <dt className="text-xs leading-4 text-muted-foreground">{p.rotulo}</dt>
      <dd
        className={
          p.alerta
            ? "mt-auto truncate text-base leading-6 font-semibold text-destructive tabular-nums"
            : "mt-auto truncate text-base leading-6 font-semibold tabular-nums"
        }
      >
        {p.valor}
      </dd>
    </div>
  );
}

export function NumerosDosRecebimentos({
  indicadores,
}: {
  indicadores: Indicadores;
}) {
  const itens = [
    [
      "administrativos aguardando",
      String(indicadores.totalAdministrativos),
      false,
    ],
    ["RPVs aguardando", String(indicadores.totalRpvs), false],
    ["precatórios", String(indicadores.totalPrecatorios), false],
    ["aguardando no total", dinheiro(indicadores.valorTotal), false],
    ["previstos em 30 dias", dinheiro(indicadores.valorProximos30), false],
    [
      "administrativos atrasados",
      String(indicadores.administrativosAtrasados),
      indicadores.administrativosAtrasados > 0,
    ],
    [
      "RPVs com prazo excedido",
      String(indicadores.rpvsAtrasados),
      indicadores.rpvsAtrasados > 0,
    ],
    ["em acompanhamento", String(indicadores.emAcompanhamento), false],
  ] as const;
  return (
    <dl className="grid grid-cols-2 rounded-md border sm:grid-cols-4 lg:grid-cols-8">
      {itens.map(([rotulo, valor, alerta]) => (
        <Numero key={rotulo} rotulo={rotulo} valor={valor} alerta={alerta} />
      ))}
    </dl>
  );
}
