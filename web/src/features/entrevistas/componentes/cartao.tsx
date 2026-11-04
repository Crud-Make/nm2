import { cn } from "cn";

import { nota } from "../formatacao";
import type { Candidato } from "../rotulos";
import { STATUS, classeDoStatus } from "../rotulos";

export function Cartao({ candidato, aoAbrir }: { candidato: Candidato; aoAbrir: () => void }) {
  const contato = candidato.email ?? candidato.whatsapp;
  return (
    <button
      type="button"
      onClick={aoAbrir}
      className="flex w-full items-center gap-4 rounded-xl border bg-card p-4 text-left hover:bg-pairar"
    >
      <Avatar candidato={candidato} />
      <span className="min-w-0 flex-1">
        <span className="block truncate font-medium">{candidato.nome}</span>
        <span className="block truncate text-sm text-muted-foreground">{candidato.vaga}</span>
        <span className="block truncate text-xs text-muted-foreground">{contato}</span>
      </span>
      {candidato.notaGeral !== undefined && (
        <span className="shrink-0 text-sm tabular-nums" aria-label="Nota geral">
          {nota(candidato.notaGeral)}
        </span>
      )}
      <span
        className={cn(
          "shrink-0 rounded-lg border px-2 py-0.5 text-xs",
          classeDoStatus(candidato.status),
        )}
      >
        {STATUS[candidato.status]}
      </span>
    </button>
  );
}

function Avatar({ candidato }: { candidato: Candidato }) {
  const letra = candidato.nome.trim().charAt(0).toUpperCase();
  if (candidato.fotoEnviada === true) {
    return (
      <img
        src={`/v1/candidatos/${candidato.id}/foto`}
        alt=""
        className="size-12 shrink-0 rounded-full object-cover"
      />
    );
  }
  return (
    <span className="grid size-12 shrink-0 place-items-center rounded-full bg-muted text-sm font-medium">
      {letra === "" ? "?" : letra}
    </span>
  );
}
