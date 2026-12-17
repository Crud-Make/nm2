import { cn } from "cn";

import { DIA_E_HORA, fimDe, horaDe, porDia, rotuloDoDia } from "../datas";
import { useRotuloDoTipo, useTituloDa } from "../api/audiencias";
import { CORES_DO_SEMAFORO, corDoPreparo, type AudienciaDaLista } from "../rotulos";

function Preparo({ preparo }: { preparo: number }) {
  return (
    <span className="shrink-0 text-right">
      <span
        className={cn(
          "block text-sm font-bold tabular-nums",
          corDoPreparo(preparo, "text-foreground"),
        )}
      >
        {preparo}%
      </span>
      <span className="block text-[10px] text-muted-foreground">preparo</span>
    </span>
  );
}

function Resumo({ a }: { a: AudienciaDaLista }) {
  const tipo = useRotuloDoTipo();
  const tituloDa = useTituloDa();
  const advogado = a.advogado === undefined ? "Sem advogado definido" : `Adv. ${a.advogado.nome}`;
  const preparador = a.colaborador === undefined ? "" : ` · Prep. ${a.colaborador.nome}`;
  return (
    <span className="min-w-0 flex-1">
      <span className="flex flex-wrap items-center gap-2">
        <span className="font-mono text-xs text-muted-foreground">
          {DIA_E_HORA.format(new Date(a.dataHora))}–{horaDe(fimDe(a))}
        </span>
        <span className="rounded border px-1.5 text-[10px]">{tipo(a.tipo)}</span>
        {a.numeroProcesso !== undefined && (
          <span className="truncate font-mono text-[11px] text-muted-foreground">
            {a.numeroProcesso}
          </span>
        )}
      </span>
      <span className="mt-0.5 block truncate text-sm font-medium">{tituloDa(a)}</span>
      <span className="block truncate text-xs text-muted-foreground">{a.cliente.nome}</span>
      <span className="mt-0.5 block truncate text-[11px] text-muted-foreground">
        {advogado}
        {preparador}
      </span>
    </span>
  );
}

function Linha({ a, aoAbrir }: { a: AudienciaDaLista; aoAbrir: (id: string) => void }) {
  return (
    <button
      type="button"
      onClick={() => aoAbrir(a.id)}
      className="flex w-full items-center gap-3 rounded-lg border bg-card p-3.5 text-left transition-colors hover:bg-(--agenda-cartao-pairar)"
    >
      <span
        className={cn("h-2.5 w-2.5 shrink-0 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
        title={a.semaforo.rotulo}
      />
      <Resumo a={a} />
      <Preparo preparo={a.preparo} />
    </button>
  );
}

export function ListaPorDia(p: { itens: AudienciaDaLista[]; aoAbrir: (id: string) => void }) {
  const grupos = [...porDia(p.itens).entries()].sort(([a], [b]) => a.localeCompare(b));
  return (
    <div className="space-y-5">
      {grupos.map(([dia, doDia]) => (
        <section key={dia}>
          <h3 className="mb-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
            {rotuloDoDia(dia)}
          </h3>
          <div className="space-y-2">
            {doDia.map((a) => (
              <Linha key={a.id} a={a} aoAbrir={p.aoAbrir} />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
