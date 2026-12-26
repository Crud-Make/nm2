import { cn } from "cn";
import type { CSSProperties } from "react";

import type { Evento } from "../../api/eventos";
import { hora } from "./datas";
import { COR_DO_TIPO, tipoDe } from "./rotulos";

interface Props {
  evento: Evento;
  aoAbrir: (evento: Evento) => void;
  style?: CSSProperties;
  className?: string;
}

export function CartaoDoEvento({ evento, aoAbrir, style, className }: Props) {
  const concluida = evento.status === "concluida";
  return (
    <button
      type="button"
      title={evento.descricao}
      style={style}
      onClick={(e) => {
        e.stopPropagation();
        aoAbrir(evento);
      }}
      className={cn(
        "w-full overflow-hidden rounded-md border-l-2 bg-card px-1.5 py-0.5 text-left text-xs hover:bg-pairar",
        COR_DO_TIPO[tipoDe(evento)],
        concluida && "text-muted-foreground line-through",
        className,
      )}
    >
      {evento.inicio && <span className="mr-1 tabular-nums">{hora.format(new Date(evento.inicio))}</span>}
      {evento.descricao}
    </button>
  );
}
