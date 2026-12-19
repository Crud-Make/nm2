import type { Evento } from "../../api/eventos";
import { CartaoDoEvento } from "./cartao-do-evento";
import { diaCompleto, inicioDoDia } from "./datas";

interface Props {
  eventos: Evento[];
  aoAbrir: (evento: Evento) => void;
}

export function VisaoLista({ eventos, aoAbrir }: Props) {
  const porDia = new Map<number, Evento[]>();
  for (const e of [...eventos].sort((a, b) => (a.inicio ?? "").localeCompare(b.inicio ?? ""))) {
    const dia = inicioDoDia(new Date(e.inicio ?? "")).getTime();
    porDia.set(dia, [...(porDia.get(dia) ?? []), e]);
  }
  return (
    <div className="space-y-4">
      {[...porDia].map(([dia, doDia]) => (
        <section key={dia}>
          <h3 className="mb-1 text-sm font-medium first-letter:uppercase">
            {diaCompleto.format(dia)}
          </h3>
          <div className="space-y-1">
            {doDia.map((e) => (
              <CartaoDoEvento key={e.id} evento={e} aoAbrir={aoAbrir} className="py-1.5 text-sm" />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}
