import { cn } from "cn";

import type { Evento } from "../../api/eventos";
import { CartaoDoEvento } from "./cartao-do-evento";
import { diaDaSemana, inicioDaSemana, mesmoDia, somarDias } from "./datas";

// spec 098: no mês cada evento ocupa uma linha, cortado com "…" (o title tem o texto inteiro)
const UMA_LINHA = "truncate leading-[18px] whitespace-nowrap";

interface Props {
  data: Date;
  eventos: Evento[];
  aoAbrir: (evento: Evento) => void;
  aoCriar: (inicio: Date) => void;
}

export function VisaoMes({ data, eventos, aoAbrir, aoCriar }: Props) {
  const primeiro = inicioDaSemana(new Date(data.getFullYear(), data.getMonth(), 1));
  const dias = Array.from({ length: 42 }, (_, i) => somarDias(primeiro, i));
  const hoje = new Date();
  return (
    <div className="grid grid-cols-7 overflow-hidden rounded-lg border">
      {dias.slice(0, 7).map((d) => (
        <div key={d.getDay()} className="border-b py-1.5 text-center text-xs text-muted-foreground">
          {diaDaSemana.format(d).replace(".", "")}
        </div>
      ))}
      {dias.map((dia) => {
        const doDia = eventos.filter((e) => e.inicio && mesmoDia(new Date(e.inicio), dia));
        return (
          <div
            key={dia.toISOString()}
            className={cn("min-h-20 border-b border-l p-1", dia.getMonth() !== data.getMonth() && "bg-muted/40")}
          >
            <button
              type="button"
              aria-label={`Novo evento em ${dia.toLocaleDateString("pt-BR")}`}
              onClick={() => aoCriar(dia)}
              className={cn(
                "mb-0.5 rounded px-1 text-xs tabular-nums hover:bg-pairar",
                mesmoDia(dia, hoje) && "font-semibold text-primary",
              )}
            >
              {dia.getDate()}
            </button>
            <div className="space-y-0.5">
              {doDia.map((e) => (
                <CartaoDoEvento key={e.id} evento={e} aoAbrir={aoAbrir} className={UMA_LINHA} />
              ))}
            </div>
          </div>
        );
      })}
    </div>
  );
}
