import { cn } from "cn";

import { DIA_E_HORA, fimDe, horaDe, porDia, rotuloDoDia } from "../datas";
import { useRotuloDoTipo, useTituloDa } from "../api/audiencias";
import { CORES_DO_SEMAFORO, corDoPreparo, type AudienciaDaLista } from "../rotulos";

function Preparo({ preparo }: { preparo: number }) {
  return (
    <span
      className={cn(
        "w-14 shrink-0 text-right text-xs font-semibold tabular-nums",
        corDoPreparo(preparo, "text-foreground"),
      )}
      title="preparo"
    >
      {preparo}%
    </span>
  );
}

// lista densa (spec 098): uma linha de 38 px, colunas fixas; detalhes no title
function Linha({ a, aoAbrir }: { a: AudienciaDaLista; aoAbrir: (id: string) => void }) {
  const tipo = useRotuloDoTipo();
  const tituloDa = useTituloDa();
  const advogado = a.advogado === undefined ? "Sem advogado definido" : `Adv. ${a.advogado.nome}`;
  const preparador = a.colaborador === undefined ? "" : ` · Prep. ${a.colaborador.nome}`;
  return (
    <button
      type="button"
      onClick={() => aoAbrir(a.id)}
      title={`${tituloDa(a)} · ${a.cliente.nome} · ${advogado}${preparador}`}
      className="flex h-[38px] w-full items-center gap-3 px-3 text-left text-sm transition-colors hover:bg-(--agenda-cartao-pairar) focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
    >
      <span
        className={cn("size-2 shrink-0 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
        title={a.semaforo.rotulo}
      />
      <span className="w-32 shrink-0 font-mono text-xs whitespace-nowrap text-muted-foreground tabular-nums">
        {DIA_E_HORA.format(new Date(a.dataHora))}–{horaDe(fimDe(a))}
      </span>
      <span className="w-24 shrink-0 truncate">
        <span className="rounded border px-1.5 text-[11px]">{tipo(a.tipo)}</span>
      </span>
      <span className="min-w-0 flex-1 truncate font-medium uppercase">{tituloDa(a)}</span>
      <span className="hidden w-44 shrink-0 truncate text-xs text-muted-foreground lg:block">
        {a.cliente.nome}
      </span>
      <span className="hidden w-48 shrink-0 truncate font-mono text-[11px] text-muted-foreground md:block">
        {a.numeroProcesso ?? ""}
      </span>
      <span className="hidden w-48 shrink-0 truncate text-xs text-muted-foreground xl:block">
        {advogado}
        {preparador}
      </span>
      <Preparo preparo={a.preparo} />
    </button>
  );
}

export function ListaPorDia(p: { itens: AudienciaDaLista[]; aoAbrir: (id: string) => void }) {
  const grupos = [...porDia(p.itens).entries()].sort(([a], [b]) => a.localeCompare(b));
  return (
    <div className="overflow-hidden rounded-lg border bg-card">
      {grupos.map(([dia, doDia]) => (
        <section key={dia}>
          <h3 className="flex h-7 items-center border-b bg-muted/50 px-3 text-xs font-semibold text-muted-foreground">
            {rotuloDoDia(dia)}
          </h3>
          <div className="divide-y border-b last:border-b-0">
            {doDia.map((a) => (
              <Linha key={a.id} a={a} aoAbrir={p.aoAbrir} />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
