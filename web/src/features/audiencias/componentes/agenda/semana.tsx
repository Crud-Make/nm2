import { cn } from "cn";

import { Carregando, Esqueleto } from "@/ui/estado";

import { cabecalhoDoDia, diasDaSemana, porDia } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { CartaoDaAgenda } from "./cartao-da-agenda";
import { GradeDeHoras } from "./grade-de-horas";

interface Props {
  segunda: string;
  hoje: string;
  itens: AudienciaDaLista[];
  aoAbrir: (a: AudienciaDaLista) => void;
  aoNovaEm: (dataHora: string) => void;
}

// celular: a semana vira lista de dias; cada dia abre Nova audiência às 09:00
function ListaDeDias({ segunda, hoje, itens, aoAbrir, aoNovaEm }: Props) {
  const grupos = porDia(itens);
  return (
    <div className="divide-y divide-(--agenda-linha) overflow-hidden rounded-lg border border-(--agenda-linha) md:hidden">
      {diasDaSemana(segunda).map((dia) => {
        const doDia = (grupos.get(dia) ?? []).sort((a, b) => a.dataHora.localeCompare(b.dataHora));
        const c = cabecalhoDoDia(dia);
        return (
          <section
            key={dia}
            aria-label={c.data}
            className={cn(
              "space-y-2 p-2.5",
              dia === hoje ? "bg-(--agenda-coluna-hoje)" : "bg-(--agenda-coluna)",
            )}
          >
            <div className="flex items-center justify-between">
              <p className="text-sm font-semibold text-(--agenda-cartao-texto)">
                <span className="uppercase">{c.semana}</span> {c.numero}
                {dia === hoje && <span className="ml-1.5 text-xs text-(--agenda-azul)">hoje</span>}
              </p>
              <button
                type="button"
                onClick={() => aoNovaEm(`${dia}T09:00`)}
                className="h-7 rounded-md px-2 text-xs font-medium text-(--agenda-azul) hover:bg-(--agenda-gelo)"
              >
                + Nova
              </button>
            </div>
            {doDia.map((a) => (
              <CartaoDaAgenda key={a.id} a={a} aoAbrir={aoAbrir} />
            ))}
            {doDia.length === 0 && <p className="text-xs text-(--agenda-suave)">Livre</p>}
          </section>
        );
      })}
    </div>
  );
}

export function Semana(p: Props) {
  return (
    <>
      <ListaDeDias {...p} />
      <div className="hidden md:block">
        <GradeDeHoras {...p} />
      </div>
    </>
  );
}

export function EsqueletoDaSemana() {
  return (
    <Carregando rotulo="Carregando a agenda">
      <div className="grid grid-cols-[3.5rem_repeat(7,minmax(0,1fr))] gap-px overflow-hidden rounded-lg border border-(--agenda-linha)">
        {Array.from({ length: 8 }, (_, i) => (
          <div key={i} className="space-y-2 p-2">
            <Esqueleto className="h-6 w-10" />
            {i > 0 && i % 2 === 1 && <Esqueleto className="h-[60px] w-full" />}
            {i === 3 && <Esqueleto className="mt-16 h-[60px] w-full" />}
          </div>
        ))}
      </div>
    </Carregando>
  );
}
