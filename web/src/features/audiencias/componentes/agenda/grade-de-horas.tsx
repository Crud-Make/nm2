import { cn } from "cn";

import { cabecalhoDoDia, diasDaSemana, minutosDe, porDia } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { CartaoDaAgenda } from "./cartao-da-agenda";

// spec 080, item 2: 7h às 20h, uma linha por hora
export const PRIMEIRA_HORA = 7;
export const HORAS = Array.from({ length: 13 }, (_, i) => PRIMEIRA_HORA + i);
const LINHA = 64;

function doisDigitos(n: number) {
  return String(n).padStart(2, "0");
}

// fora da grade, o cartão encosta na primeira ou na última linha
function topo(a: AudienciaDaLista): number {
  const minutos = minutosDe(a.dataHora) - PRIMEIRA_HORA * 60;
  const limite = (HORAS.length - 1) * LINHA;
  return Math.min(Math.max((minutos / 60) * LINHA, 0), limite);
}

interface Props {
  segunda: string;
  hoje: string;
  itens: AudienciaDaLista[];
  aoAbrir: (a: AudienciaDaLista) => void;
  aoNovaEm: (dataHora: string) => void;
}

function Horarios(p: { dia: string; aoNovaEm: (dataHora: string) => void }) {
  const { data } = cabecalhoDoDia(p.dia);
  return HORAS.map((h) => (
    <button
      key={h}
      type="button"
      aria-label={`Nova audiência em ${data} às ${doisDigitos(h)}:00`}
      onClick={() => p.aoNovaEm(`${p.dia}T${doisDigitos(h)}:00`)}
      style={{ height: LINHA }}
      className="block w-full border-b border-(--agenda-linha) hover:bg-(--agenda-gelo) focus-visible:bg-(--agenda-gelo) focus-visible:outline-none"
    />
  ));
}

function Coluna(
  p: Omit<Props, "segunda" | "itens"> & {
    dia: string;
    doDia: AudienciaDaLista[];
  },
) {
  const porHora = new Map<number, number>();
  return (
    <div
      className={cn(
        "relative border-l border-(--agenda-linha)",
        p.dia === p.hoje ? "bg-(--agenda-coluna-hoje)" : "bg-(--agenda-coluna)",
      )}
    >
      <Horarios dia={p.dia} aoNovaEm={p.aoNovaEm} />
      {p.doDia.map((a) => {
        const y = topo(a);
        const lado = porHora.get(y) ?? 0;
        porHora.set(y, lado + 1);
        return (
          <div
            key={a.id}
            className="absolute right-1 z-10"
            style={{ top: y + 2 + lado * 6, left: 4 + lado * 10 }}
          >
            <CartaoDaAgenda a={a} aoAbrir={p.aoAbrir} />
          </div>
        );
      })}
    </div>
  );
}

function Cabecalhos({ segunda, hoje }: { segunda: string; hoje: string }) {
  return (
    <div className="grid grid-cols-[3.5rem_repeat(7,minmax(0,1fr))] border-b border-(--agenda-linha)">
      <span />
      {diasDaSemana(segunda).map((dia) => {
        const c = cabecalhoDoDia(dia);
        return (
          <div
            key={dia}
            aria-current={dia === hoje ? "date" : undefined}
            className={cn(
              "flex items-baseline gap-1.5 border-l border-(--agenda-linha) px-2 py-1.5",
              dia === hoje
                ? "bg-(--agenda-marinho) text-(--agenda-marinho-texto)"
                : "text-(--agenda-cartao-texto)",
            )}
          >
            <span className="text-[11px] font-semibold tracking-wide uppercase opacity-80">
              {c.semana}
            </span>
            <span className="text-base font-semibold tabular-nums">{c.numero}</span>
          </div>
        );
      })}
    </div>
  );
}

// desktop: a grade da semana; clicar num horário vazio abre Nova audiência naquela hora
export function GradeDeHoras({ segunda, hoje, itens, aoAbrir, aoNovaEm }: Props) {
  const grupos = porDia(itens);
  return (
    <div className="overflow-hidden rounded-lg border border-(--agenda-linha) bg-(--agenda-coluna)">
      <Cabecalhos segunda={segunda} hoje={hoje} />
      <div className="grid grid-cols-[3.5rem_repeat(7,minmax(0,1fr))]">
        <div>
          {HORAS.map((h) => (
            <div
              key={h}
              style={{ height: LINHA }}
              className="border-b border-(--agenda-linha) pt-1 pr-2 text-right font-mono text-[11px] text-(--agenda-suave) tabular-nums"
            >
              {doisDigitos(h)}:00
            </div>
          ))}
        </div>
        {diasDaSemana(segunda).map((dia) => (
          <Coluna
            key={dia}
            dia={dia}
            hoje={hoje}
            doDia={(grupos.get(dia) ?? []).sort((a, b) => a.dataHora.localeCompare(b.dataHora))}
            aoAbrir={aoAbrir}
            aoNovaEm={aoNovaEm}
          />
        ))}
      </div>
    </div>
  );
}
