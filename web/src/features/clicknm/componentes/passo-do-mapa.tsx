import { cn } from "cn";

import type { Status } from "../api/tipos";
import type { Rascunho } from "../mapa";
import type { PassoDoMapa } from "./use-editor-de-status";

interface Props {
  saem: readonly Status[];
  destinos: readonly Rascunho[];
  mapa: PassoDoMapa;
  aoEscolher: (deId: string, chave: string) => void;
}

// antes de gravar: para onde vão as tarefas de cada status que deixa de valer (spec 055, item 5)
export function PassoDoMapaDeStatus({ saem, destinos, mapa, aoEscolher }: Props) {
  return (
    <section
      aria-label="Para onde vão as tarefas"
      className="flex flex-col gap-2 rounded-lg border p-3"
    >
      <h2 className="text-[13px] font-semibold">Para onde vão as tarefas destes status</h2>
      <ul className="flex flex-col gap-2">
        {saem.map((s) => (
          <Destino
            key={s.id}
            saindo={s}
            destinos={destinos}
            escolhido={mapa.escolhas[s.id] ?? ""}
            falta={mapa.faltam.includes(s.id)}
            aoEscolher={(chave) => aoEscolher(s.id, chave)}
          />
        ))}
      </ul>
    </section>
  );
}

interface DestinoProps {
  saindo: Status;
  destinos: readonly Rascunho[];
  escolhido: string;
  falta: boolean;
  aoEscolher: (chave: string) => void;
}

function Destino({ saindo, destinos, escolhido, falta, aoEscolher }: DestinoProps) {
  return (
    <li className="flex items-center gap-2 text-[13px]">
      <span aria-hidden className="size-2 rounded-full" style={{ backgroundColor: saindo.cor }} />
      <span className={cn("w-40 truncate", falta && "font-medium text-destructive")}>
        {saindo.nome}
      </span>
      <span className="text-muted-foreground">vai para</span>
      <select
        aria-label={`Destino das tarefas de ${saindo.nome}`}
        aria-invalid={falta}
        value={escolhido}
        onChange={(e) => aoEscolher(e.target.value)}
        className="h-8 flex-1 rounded-md border border-input bg-card px-2 aria-invalid:border-destructive"
      >
        {destinos.map((d) => (
          <option key={d.chave} value={d.chave}>
            {d.nome.trim() || "status sem nome"}
          </option>
        ))}
      </select>
    </li>
  );
}
