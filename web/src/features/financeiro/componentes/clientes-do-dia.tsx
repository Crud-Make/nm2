import { type Recebivel, useAbertasDoDia } from "../api/recebiveis";
import { dataBr, dinheiro } from "../formatacao";

function Cliente({ p }: { p: Recebivel }) {
  const telefone = p.contato.telefone === undefined ? "" : ` · ${p.contato.telefone}`;
  return (
    <li className="flex flex-wrap items-baseline justify-between gap-2 px-3 py-2">
      <span className="flex flex-col">
        <span className="font-medium">{p.contato.nome}</span>
        <span className="text-xs text-muted-foreground">
          {p.descricao} · parcela {p.numero}
          {telefone}
        </span>
      </span>
      <span className={p.vencida ? "text-destructive tabular-nums" : "tabular-nums"}>
        {dinheiro(p.valorCentavos)}
      </span>
    </li>
  );
}

function Lista({ itens, total }: { itens: Recebivel[]; total: number }) {
  if (itens.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma cobrança em aberto neste dia.</p>;
  }
  return (
    <>
      <ul className="divide-y rounded-md border text-sm">
        {itens.map((p) => (
          <Cliente key={p.id} p={p} />
        ))}
      </ul>
      {total > itens.length ? (
        <p className="text-xs text-muted-foreground">
          Mostrando {itens.length} de {total}.
        </p>
      ) : null}
    </>
  );
}

export function ClientesDoDia({ dia }: { dia: string }) {
  const consulta = useAbertasDoDia(dia);
  return (
    <section aria-label={`Clientes de ${dataBr(dia)}`} className="flex flex-col gap-2">
      <h4 className="text-sm font-medium">Cobranças em aberto em {dataBr(dia)}</h4>
      {consulta.isPending ? (
        <p className="text-sm text-muted-foreground">Carregando os clientes do dia…</p>
      ) : consulta.isError ? (
        <p role="alert" className="text-sm text-destructive">
          Não deu para carregar os clientes do dia.{" "}
          <button type="button" className="underline" onClick={() => void consulta.refetch()}>
            Tentar de novo
          </button>
        </p>
      ) : (
        <Lista itens={consulta.data.itens} total={consulta.data.total} />
      )}
    </section>
  );
}
