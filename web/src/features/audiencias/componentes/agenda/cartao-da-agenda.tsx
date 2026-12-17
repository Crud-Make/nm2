import { cn } from "cn";

import { useTituloDa } from "../../api/audiencias";
import { horaDe } from "../../datas";
import { CORES_DO_SEMAFORO, type AudienciaDaLista } from "../../rotulos";
import { Sala, modalidade } from "./sala";

function Cabeca({ a }: { a: AudienciaDaLista }) {
  return (
    <span className="flex items-center justify-between gap-2">
      <span className="font-mono text-xs font-semibold tabular-nums">
        {horaDe(a.dataHora)}
        <span className="font-sans font-normal text-(--agenda-suave)"> · {modalidade(a)}</span>
      </span>
      <span
        className={cn("h-2 w-2 shrink-0 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
        title={`Preparo: ${a.semaforo.rotulo} (${a.preparo}%)`}
      />
    </span>
  );
}

export function CartaoDaAgenda(p: {
  a: AudienciaDaLista;
  aoAbrir: (a: AudienciaDaLista) => void;
  className?: string;
}) {
  const tituloDa = useTituloDa();
  const { a } = p;
  const titulo = tituloDa(a);
  return (
    <article
      className={cn(
        "overflow-hidden rounded-md border border-l-4 border-(--agenda-cartao-borda) border-l-(--agenda-azul) bg-(--agenda-cartao) text-(--agenda-cartao-texto) transition-colors hover:bg-(--agenda-cartao-pairar)",
        p.className,
      )}
    >
      <button
        type="button"
        onClick={() => p.aoAbrir(a)}
        aria-label={`${horaDe(a.dataHora)} ${titulo}`}
        className="block w-full px-2 pt-1.5 pb-1 text-left focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <Cabeca a={a} />
        <span className="mt-0.5 block truncate text-sm font-medium">{titulo}</span>
        {a.titulo !== undefined && a.titulo.trim() !== "" && (
          <span className="block truncate text-xs text-(--agenda-suave)">{a.cliente.nome}</span>
        )}
      </button>
      <div className="px-2 pb-1.5 empty:hidden">
        <Sala a={a} />
      </div>
    </article>
  );
}
