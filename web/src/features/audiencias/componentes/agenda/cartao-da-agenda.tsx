import { cn } from "cn";

import { useTituloDa } from "../../api/audiencias";
import { faixaDe } from "../../datas";
import { CORES_DO_SEMAFORO, type AudienciaDaLista } from "../../rotulos";
import { Sala, modalidade } from "./sala";

// altura em px na grade; sem altura (lista do celular), o cartão mostra tudo
type Detalhe = "linha" | "curto" | "completo";

function detalheDa(altura?: number): Detalhe {
  if (altura === undefined || altura >= 92) return "completo";
  return altura < 44 ? "linha" : "curto";
}

function Ponto({ a }: { a: AudienciaDaLista }) {
  return (
    <span
      className={cn("h-2 w-2 shrink-0 rounded-full", CORES_DO_SEMAFORO[a.semaforo.cor].ponto)}
      title={`Preparo: ${a.semaforo.rotulo} (${a.preparo}%)`}
    />
  );
}

function Conteudo({
  a,
  detalhe,
  titulo,
}: {
  a: AudienciaDaLista;
  detalhe: Detalhe;
  titulo: string;
}) {
  if (detalhe === "linha") {
    return (
      <span className="flex min-w-0 items-center gap-1.5 text-xs leading-tight">
        <span className="shrink-0 font-mono font-semibold tabular-nums">{faixaDe(a)}</span>
        <span className="truncate font-medium">{titulo}</span>
      </span>
    );
  }
  const comTitulo = a.titulo !== undefined && a.titulo.trim() !== "";
  return (
    <>
      <span className="flex items-center justify-between gap-2">
        <span className="truncate font-mono text-xs font-semibold tabular-nums">
          {faixaDe(a)}
          {detalhe === "completo" && (
            <span className="font-sans font-normal text-(--agenda-suave)"> · {modalidade(a)}</span>
          )}
        </span>
        <Ponto a={a} />
      </span>
      <span className="mt-0.5 block truncate text-sm leading-snug font-semibold">{titulo}</span>
      {detalhe === "completo" && comTitulo && (
        <span className="block truncate text-xs text-(--agenda-suave)">{a.cliente.nome}</span>
      )}
    </>
  );
}

export function CartaoDaAgenda(p: {
  a: AudienciaDaLista;
  aoAbrir: (a: AudienciaDaLista) => void;
  altura?: number;
  className?: string;
}) {
  const tituloDa = useTituloDa();
  const { a } = p;
  const titulo = tituloDa(a);
  const detalhe = detalheDa(p.altura);
  return (
    <article
      data-faixa={faixaDe(a)}
      className={cn(
        "flex flex-col overflow-hidden rounded-md border border-l-4 border-(--agenda-cartao-borda) border-l-(--agenda-azul) bg-(--agenda-cartao) text-(--agenda-cartao-texto) transition-colors hover:bg-(--agenda-cartao-pairar)",
        p.className,
      )}
      style={p.altura === undefined ? undefined : { height: p.altura }}
    >
      <button
        type="button"
        onClick={() => p.aoAbrir(a)}
        aria-label={`${faixaDe(a)} ${titulo}`}
        className={cn(
          "block w-full min-w-0 flex-1 overflow-hidden text-left focus-visible:ring-2 focus-visible:ring-(--agenda-azul) focus-visible:outline-none focus-visible:ring-inset",
          detalhe === "linha" ? "px-1.5 py-0.5" : "px-2 pt-1 pb-1",
        )}
      >
        <Conteudo a={a} detalhe={detalhe} titulo={titulo} />
      </button>
      {detalhe === "completo" && (
        <div className="shrink-0 truncate px-2 pb-1.5 empty:hidden">
          <Sala a={a} />
        </div>
      )}
    </article>
  );
}
