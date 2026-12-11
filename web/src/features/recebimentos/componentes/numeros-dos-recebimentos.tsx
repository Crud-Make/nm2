import { dinheiro } from "../formatacao";
import type { Indicadores } from "../indicadores";

function Numero(p: { rotulo: string; valor: string; alerta?: boolean }) {
  return (
    <div className="flex flex-col gap-1 border-l border-border pl-4 first:border-l-0 first:pl-0">
      <dt className="text-xs text-muted-foreground">{p.rotulo}</dt>
      <dd
        className={
          p.alerta
            ? "text-xl font-semibold text-destructive tabular-nums"
            : "text-xl font-semibold tabular-nums"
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
    <dl className="grid grid-cols-2 gap-4 sm:grid-cols-4">
      {itens.map(([rotulo, valor, alerta]) => (
        <Numero key={rotulo} rotulo={rotulo} valor={valor} alerta={alerta} />
      ))}
    </dl>
  );
}
