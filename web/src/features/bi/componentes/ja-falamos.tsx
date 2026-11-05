import type { PainelPosVenda } from "../api/pos-venda";
import { CANAL, MOTIVO, rotuloDe } from "../pos-venda";
import { diaMes } from "../semana";

type Registro = PainelPosVenda["jaFalamos"][number];

function Linha({ h }: { h: Registro }) {
  return (
    <li className="flex min-w-0 items-start gap-3 rounded-md bg-muted p-3">
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-baseline gap-2">
          <span className="truncate text-sm font-medium">{h.nome}</span>
          <span className="text-xs text-muted-foreground">
            {rotuloDe(MOTIVO, h.motivo)} · {rotuloDe(CANAL, h.canal)} · {h.registradoPor}
          </span>
        </div>
        {h.observacao && (
          <p className="mt-1 text-xs leading-relaxed text-muted-foreground">{h.observacao}</p>
        )}
      </div>
      <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
        {diaMes(h.registradoEm)}
      </span>
    </li>
  );
}

// para ninguém ligar duas vezes (spec 039, item 21)
export function JaFalamos({ itens }: { itens: PainelPosVenda["jaFalamos"] }) {
  return (
    <section className="space-y-3 rounded-lg border bg-card p-4">
      <div className="flex flex-wrap items-baseline gap-2">
        <h2 className="text-sm font-semibold">Já falamos</h2>
        <span className="text-xs text-muted-foreground">
          os últimos contatos de pós-venda registrados pelo escritório
        </span>
      </div>
      {itens.length === 0 ? (
        <p className="rounded-md bg-muted p-3 text-xs text-muted-foreground">
          Nenhum contato de pós-venda registrado ainda. Depois de falar com alguém, use “Registrar
          contato”: é isso que impede duas pessoas do escritório de ligarem para o mesmo cliente.
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {itens.map((h) => (
            <Linha key={`${h.clienteId}-${h.ocasiao}`} h={h} />
          ))}
        </ul>
      )}
    </section>
  );
}
