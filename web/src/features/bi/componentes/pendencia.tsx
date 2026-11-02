import { cn } from "cn";
import { useState } from "react";

import type { ContatoBI } from "../api/semana";
import { diaMes } from "../semana";

interface Props {
  titulo: string;
  explica: string;
  contatos: ContatoBI[] | null;
  tom: string;
  aoAbrir: (conversaId: string) => void;
}

function Lista({ contatos, aoAbrir }: { contatos: ContatoBI[]; aoAbrir: Props["aoAbrir"] }) {
  const [tudo, setTudo] = useState(false);
  const mostrar = tudo ? contatos : contatos.slice(0, 4);
  return (
    <div className="flex flex-col gap-0.5">
      {mostrar.map((c) => (
        <button
          key={c.contatoId + c.quando}
          type="button"
          onClick={() => aoAbrir(c.conversaId)}
          className="-mx-2 flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-left hover:bg-pairar"
        >
          <span className="min-w-0 flex-1 truncate text-xs">{c.nome}</span>
          <span className="shrink-0 text-[10px] text-muted-foreground tabular-nums">
            {diaMes(c.quando)}
          </span>
        </button>
      ))}
      {contatos.length > 4 && (
        <button
          type="button"
          onClick={() => setTudo((t) => !t)}
          className="px-0.5 pt-1 text-left text-[11px] text-canal-acento-texto hover:underline"
        >
          {tudo ? "Mostrar menos" : `Ver os outros ${contatos.length - 4}`}
        </button>
      )}
    </div>
  );
}

function Corpo({ contatos, aoAbrir }: Pick<Props, "contatos" | "aoAbrir">) {
  if (contatos === null)
    return <p className="text-xs text-muted-foreground">Ainda não disponível.</p>;
  if (contatos.length === 0)
    return <p className="text-xs text-muted-foreground">Nada pendente aqui.</p>;
  return <Lista contatos={contatos} aoAbrir={aoAbrir} />;
}

export function Pendencia({ titulo, explica, contatos, tom, aoAbrir }: Props) {
  const total = contatos?.length ?? 0;
  return (
    <section aria-label={titulo} className="min-w-0 rounded-lg border p-4">
      <div className="mb-1 flex items-center gap-2">
        <span className="truncate text-sm font-medium">{titulo}</span>
        <span
          className={cn(
            "ml-auto text-lg leading-none font-semibold tabular-nums",
            total > 0 ? tom : "text-texto-4",
          )}
        >
          {contatos === null ? "—" : total}
        </span>
      </div>
      <p className="mb-3 text-xs text-muted-foreground">{explica}</p>
      <Corpo contatos={contatos} aoAbrir={aoAbrir} />
    </section>
  );
}
