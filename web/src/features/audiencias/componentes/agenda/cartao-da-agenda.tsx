import { cn } from "cn";

import { useRotuloDoTipo } from "../../api/audiencias";
import { horaDe } from "../../datas";
import { CORES_DO_SEMAFORO, type AudienciaDaLista } from "../../rotulos";
import { Sala, modalidade } from "./sala";

export function CartaoDaAgenda(p: { a: AudienciaDaLista; aoAbrir: (a: AudienciaDaLista) => void }) {
  const tipo = useRotuloDoTipo();
  const { a } = p;
  return (
    <article className="rounded-md border border-(--agenda-cartao-borda) bg-(--agenda-cartao) text-(--agenda-cartao-texto) transition-colors hover:bg-(--agenda-cartao-pairar)">
      <button
        type="button"
        onClick={() => p.aoAbrir(a)}
        aria-label={`${horaDe(a.dataHora)} ${a.cliente.nome}`}
        className="block w-full px-2.5 pt-2 pb-1.5 text-left focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <span className="flex items-center justify-between gap-2">
          <span className="font-mono text-sm font-semibold tabular-nums">{horaDe(a.dataHora)}</span>
          <span
            className={cn("h-2 w-2 shrink-0 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
            title={`Preparo: ${a.semaforo.rotulo} (${a.preparo}%)`}
          />
        </span>
        <span className="mt-1 block truncate text-sm font-medium">{a.cliente.nome}</span>
        <span className="mt-0.5 block truncate text-xs text-(--agenda-suave)">
          {tipo(a.tipo)} · {modalidade(a)}
        </span>
        {a.numeroProcesso !== undefined && (
          <span className="mt-0.5 block truncate font-mono text-[11px] text-(--agenda-suave)">
            {a.numeroProcesso}
          </span>
        )}
      </button>
      <div className="px-2.5 pb-2 empty:hidden">
        <Sala a={a} />
      </div>
    </article>
  );
}
