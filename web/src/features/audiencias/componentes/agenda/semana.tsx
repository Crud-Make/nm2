import { cn } from "cn";

import { Carregando, Esqueleto } from "@/ui/estado";

import { cabecalhoDoDia, diasDaSemana, porDia } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { CartaoDaAgenda } from "./cartao-da-agenda";

function CabecalhoDoDia({ dia, hoje }: { dia: string; hoje: boolean }) {
  const c = cabecalhoDoDia(dia);
  return (
    <div
      className={cn(
        "flex items-baseline gap-2 border-b px-2.5 py-2 md:flex-col md:gap-0",
        hoje
          ? "border-(--agenda-marinho) bg-(--agenda-marinho) text-(--agenda-marinho-texto)"
          : "border-(--agenda-linha) text-(--agenda-cartao-texto)",
      )}
    >
      <span
        className={cn(
          "text-[11px] font-semibold tracking-wide uppercase",
          hoje ? "text-(--agenda-marinho-suave)" : "text-(--agenda-suave)",
        )}
      >
        {c.semana}
        {hoje && " · hoje"}
      </span>
      <span className="text-lg leading-tight font-semibold tabular-nums">{c.numero}</span>
    </div>
  );
}

interface Props {
  segunda: string;
  hoje: string;
  itens: AudienciaDaLista[];
  aoAbrir: (a: AudienciaDaLista) => void;
}

// segunda a domingo; no celular os dias ficam empilhados
export function Semana({ segunda, hoje, itens, aoAbrir }: Props) {
  const grupos = porDia(itens);
  return (
    <div className="grid grid-cols-1 overflow-hidden rounded-lg border border-(--agenda-linha) md:grid-cols-7">
      {diasDaSemana(segunda).map((dia) => {
        const doDia = (grupos.get(dia) ?? []).sort((a, b) => a.dataHora.localeCompare(b.dataHora));
        return (
          <section
            key={dia}
            aria-label={cabecalhoDoDia(dia).data}
            aria-current={dia === hoje ? "date" : undefined}
            className={cn(
              "min-w-0 border-(--agenda-linha) not-last:border-b md:min-h-[320px] md:not-last:border-r md:not-last:border-b-0",
              dia === hoje ? "bg-(--agenda-coluna-hoje)" : "bg-(--agenda-coluna)",
            )}
          >
            <CabecalhoDoDia dia={dia} hoje={dia === hoje} />
            <div className="space-y-2 p-2">
              {doDia.map((a) => (
                <CartaoDaAgenda key={a.id} a={a} aoAbrir={aoAbrir} />
              ))}
              {doDia.length === 0 && (
                <p className="px-1 py-1 text-xs text-(--agenda-suave) md:py-3">Livre</p>
              )}
            </div>
          </section>
        );
      })}
    </div>
  );
}

export function EsqueletoDaSemana() {
  return (
    <Carregando rotulo="Carregando a agenda">
      <div className="grid grid-cols-1 overflow-hidden rounded-lg border border-(--agenda-linha) md:grid-cols-7">
        {[0, 1, 2, 3, 4, 5, 6].map((i) => (
          <div
            key={i}
            className="space-y-2 border-(--agenda-linha) p-2 not-last:border-b md:min-h-[320px] md:not-last:border-r md:not-last:border-b-0"
          >
            <Esqueleto className="h-9 w-16" />
            {i % 2 === 0 && <Esqueleto className="h-[92px] w-full" />}
            {i === 2 && <Esqueleto className="h-[92px] w-full" />}
          </div>
        ))}
      </div>
    </Carregando>
  );
}
