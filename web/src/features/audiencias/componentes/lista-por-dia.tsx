import { cn } from "cn";

import { Button } from "@/ui/button";

import { DIA_E_HORA, DIA_E_HORA_POR_EXTENSO, porDia, rotuloDoDia } from "../datas";
import { useRotuloDoTipo } from "../api/audiencias";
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
  const advogado = a.advogado === undefined ? "Sem advogado definido" : `Adv. ${a.advogado.nome}`;
  const preparador = a.colaborador === undefined ? "" : ` · Prep. ${a.colaborador.nome}`;
  return (
    <span className="min-w-0 flex-1">
      <span className="flex flex-wrap items-center gap-2">
        <span className="font-mono text-xs text-muted-foreground">
          {DIA_E_HORA.format(new Date(a.dataHora))}
        </span>
        <span className="rounded border px-1.5 text-[10px]">{tipo(a.tipo)}</span>
        {a.numeroProcesso !== undefined && (
          <span className="truncate font-mono text-[11px] text-muted-foreground">
            {a.numeroProcesso}
          </span>
        )}
      </span>
      <span className="mt-0.5 block truncate text-sm font-medium">{a.cliente.nome}</span>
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
      className="flex w-full items-center gap-3 rounded-lg border bg-card p-3.5 text-left transition-colors hover:bg-pairar"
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

export function ProximaAudiencia(p: { a: AudienciaDaLista; aoAbrir: (id: string) => void }) {
  const tipo = useRotuloDoTipo();
  const { a } = p;
  return (
    <section className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-primary/30 bg-primary/5 p-5">
      <div className="min-w-0">
        <p className="text-[11px] font-semibold tracking-wide text-primary uppercase">
          Próxima audiência
        </p>
        <p className="mt-1 text-base font-semibold">
          {a.cliente.nome}{" "}
          <span className="font-normal text-muted-foreground">— {tipo(a.tipo)}</span>
        </p>
        <p className="mt-0.5 text-sm text-muted-foreground first-letter:uppercase">
          {DIA_E_HORA_POR_EXTENSO.format(new Date(a.dataHora))}
        </p>
        {a.numeroProcesso !== undefined && (
          <p className="mt-0.5 font-mono text-xs text-muted-foreground">{a.numeroProcesso}</p>
        )}
      </div>
      <div className="flex shrink-0 items-center gap-4">
        <div className="text-center">
          <p className={cn("text-2xl font-bold tabular-nums", corDoPreparo(a.preparo))}>
            {a.preparo}%
          </p>
          <p className="text-[10px] tracking-wide text-muted-foreground uppercase">Preparação</p>
        </div>
        <Button onClick={() => p.aoAbrir(a.id)}>Abrir Preparação</Button>
      </div>
    </section>
  );
}
