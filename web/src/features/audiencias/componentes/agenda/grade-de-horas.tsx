import { cn } from "cn";

import { cabecalhoDoDia, diasDaSemana, fimDe, minutosDe, porDia } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { CartaoDaAgenda } from "./cartao-da-agenda";
import { dispor } from "./disposicao";

// spec 080, item 2: 7h às 20h, uma linha por hora
export const PRIMEIRA_HORA = 7;
export const HORAS = Array.from({ length: 13 }, (_, i) => PRIMEIRA_HORA + i);
const LINHA = 52;

function doisDigitos(n: number) {
  return String(n).padStart(2, "0");
}

const ALTURA_DA_GRADE = HORAS.length * LINHA;

// spec 081, item 2: o bloco ocupa só de início a término; fora da grade, encosta na borda
export function caixaDo(a: AudienciaDaLista): { topo: number; altura: number } {
  const inicio = minutosDe(a.dataHora) - PRIMEIRA_HORA * 60;
  const duracao = (new Date(fimDe(a)).getTime() - new Date(a.dataHora).getTime()) / 60000;
  const topo = Math.min(Math.max((inicio / 60) * LINHA, 0), ALTURA_DA_GRADE - 20);
  const fim = Math.min(topo + (Math.max(duracao, 15) / 60) * LINHA, ALTURA_DA_GRADE);
  return { topo, altura: Math.max(fim - topo, 20) };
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
  return (
    <div
      className={cn(
        "relative border-l border-(--agenda-linha)",
        p.dia === p.hoje ? "bg-(--agenda-coluna-hoje)" : "bg-(--agenda-coluna)",
      )}
    >
      <Horarios dia={p.dia} aoNovaEm={p.aoNovaEm} />
      {dispor(p.doDia).map((d) => {
        const { topo, altura } = caixaDo(d.item);
        return (
          <div
            key={d.item.id}
            data-testid="bloco-da-agenda"
            className="absolute z-10 px-0.5"
            style={{
              top: topo + 1,
              height: altura - 2,
              left: `${(d.coluna / d.colunas) * 100}%`,
              width: `${100 / d.colunas}%`,
            }}
          >
            <CartaoDaAgenda
              a={d.item}
              aoAbrir={p.aoAbrir}
              altura={altura - 2}
              estreito={d.colunas > 1}
            />
          </div>
        );
      })}
    </div>
  );
}

function Cabecalhos({ segunda, hoje }: { segunda: string; hoje: string }) {
  return (
    <div className="grid grid-cols-[3.5rem_repeat(7,minmax(0,1fr))] border-b border-(--agenda-linha)">
      <span className="bg-(--agenda-marinho)" />
      {diasDaSemana(segunda).map((dia) => {
        const c = cabecalhoDoDia(dia);
        return (
          <div
            key={dia}
            aria-current={dia === hoje ? "date" : undefined}
            className={cn(
              "flex items-baseline gap-1.5 border-l border-(--agenda-linha) px-2 py-1.5",
              dia === hoje
                ? "bg-(--agenda-hoje) text-(--agenda-hoje-texto)"
                : "bg-(--agenda-marinho) text-(--agenda-marinho-texto)",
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
