import type { Recebivel } from "../api/recebiveis";
import { diaEMes, dinheiro } from "../formatacao";
import { diaDaSemana } from "../semana";

export function totaisDaSemana(itens: readonly Recebivel[]) {
  const t = { previsto: 0, recebido: 0, emAberto: 0 };
  for (const p of itens) {
    if (p.situacao === "cancelada") continue;
    t.previsto += p.valorCentavos;
    if (p.situacao === "paga") t.recebido += p.valorCentavos;
    else t.emAberto += p.valorCentavos;
  }
  return t;
}

function Situacao({ p }: { p: Recebivel }) {
  if (p.situacao === "paga") return <span className="text-muted-foreground">Paga</span>;
  if (p.vencida) return <span className="text-destructive">Atrasada</span>;
  return <span>Em aberto</span>;
}

function Linha({ p }: { p: Recebivel }) {
  return (
    <tr className="h-8 border-b border-border last:border-b-0">
      <td className="pr-3 text-xs whitespace-nowrap tabular-nums">
        {diaEMes(p.vencimento)}
        <span className="text-muted-foreground"> {diaDaSemana(p.vencimento)}</span>
      </td>
      <td className="min-w-0 truncate pr-3" title={`${p.contato.nome} · ${p.descricao}`}>
        <span className="font-medium">{p.contato.nome}</span>
        <span className="text-xs text-muted-foreground">
          {" · "}
          <span>{p.descricao}</span>
        </span>
      </td>
      <td className="pr-3 text-xs text-muted-foreground tabular-nums">{p.numero}ª</td>
      <td className="pr-3 text-right font-semibold whitespace-nowrap tabular-nums">
        {dinheiro(p.valorCentavos)}
      </td>
      <td className="text-xs">
        <Situacao p={p} />
      </td>
    </tr>
  );
}

export function TabelaDaSemana({ itens }: { itens: readonly Recebivel[] }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-[440px] table-fixed text-[13px]">
        <colgroup>
          <col className="w-[72px]" />
          <col />
          <col className="w-[52px]" />
          <col className="w-[100px]" />
          <col className="w-[72px]" />
        </colgroup>
        <thead>
          <tr className="border-b border-border text-left text-xs text-muted-foreground">
            <th className="py-1 pr-3 font-normal">Vence</th>
            <th className="py-1 pr-3 font-normal">Cliente</th>
            <th className="py-1 pr-3 font-normal">Parcela</th>
            <th className="py-1 pr-3 text-right font-normal">Valor</th>
            <th className="py-1 font-normal">Situação</th>
          </tr>
        </thead>
        <tbody>
          {itens.map((p) => (
            <Linha key={p.id} p={p} />
          ))}
        </tbody>
      </table>
    </div>
  );
}
