import { cn } from "cn";
import type { DragEvent, ReactNode } from "react";

import { useArraste, type Arraste } from "./use-arraste";

export interface ColunaDoQuadro<I> {
  id: string;
  rotulo: string;
  itens: readonly I[];
  // recolhida: só o cabeçalho, estreita, e continua aceitando o soltar
  recolhida?: boolean;
}

// sobreId: o cartão onde soltou (ausente = área vazia da coluna)
export interface Soltura {
  itemId: string;
  deColunaId: string;
  paraColunaId: string;
  sobreId?: string;
}

type ItemDe<C extends ColunaDoQuadro<unknown>> = C["itens"][number];

// C: a coluna da feature (com o que o cabeçalho dela precisa)
export interface PropsDoQuadro<C extends ColunaDoQuadro<unknown>> {
  colunas: readonly C[];
  idDoItem: (item: ItemDe<C>) => string;
  // render*: o nome que a regra do React reconhece como render prop
  renderCabecalho: (coluna: C, indice: number) => ReactNode;
  renderCartao: (item: ItemDe<C>, coluna: C) => ReactNode;
  renderVazio: (alvo: boolean) => ReactNode;
  renderRodape?: (coluna: C) => ReactNode;
  arrastavel?: boolean;
  larguraDaColuna?: string;
  aoSoltar: (soltura: Soltura) => void;
}

const ATRIBUTO_DO_ITEM = "data-quadro-item";

export function Quadro<C extends ColunaDoQuadro<unknown>>(p: PropsDoQuadro<C>) {
  const arraste = useArraste();
  const largura = p.larguraDaColuna ?? "minmax(0, 1fr)";
  const soltar = (evento: DragEvent<HTMLElement>, paraColunaId: string) => {
    const arrastado = arraste.emArraste.current;
    arraste.marcar(null);
    if (arrastado === null) return;
    const sobreId = itemSob(evento.target);
    p.aoSoltar({ itemId: arrastado.itemId, deColunaId: arrastado.colunaId, paraColunaId, sobreId });
  };
  return (
    <div
      className="grid min-w-0 gap-2"
      style={{
        gridTemplateColumns: p.colunas.map((c) => (c.recolhida ? "2.75rem" : largura)).join(" "),
      }}
    >
      {p.colunas.map((coluna, indice) => (
        <Coluna
          key={coluna.id}
          {...p}
          coluna={coluna}
          indice={indice}
          arraste={arraste}
          aoSoltarNa={soltar}
        />
      ))}
    </div>
  );
}

function itemSob(alvo: EventTarget | null): string | undefined {
  if (!(alvo instanceof Element)) return undefined;
  return alvo.closest(`[${ATRIBUTO_DO_ITEM}]`)?.getAttribute(ATRIBUTO_DO_ITEM) ?? undefined;
}

interface PropsDaColuna<C extends ColunaDoQuadro<unknown>> extends PropsDoQuadro<C> {
  coluna: C;
  indice: number;
  arraste: Arraste;
  aoSoltarNa: (evento: DragEvent<HTMLElement>, colunaId: string) => void;
}

function Coluna<C extends ColunaDoQuadro<unknown>>(p: PropsDaColuna<C>) {
  const { coluna, arraste } = p;
  const alvo = arraste.alvoId === coluna.id;
  const arrastavel = p.arrastavel ?? true;
  return (
    <section
      aria-label={coluna.rotulo}
      onDragOver={(evento) => {
        if (!arrastavel) return;
        evento.preventDefault();
        arraste.setAlvoId(coluna.id);
      }}
      onDragLeave={(evento) => {
        if (aindaDentro(evento.currentTarget, evento.relatedTarget)) return;
        arraste.setAlvoId(null);
      }}
      onDrop={(evento) => {
        evento.preventDefault();
        p.aoSoltarNa(evento, coluna.id);
      }}
      className={cn(
        "flex min-h-[200px] min-w-0 flex-col gap-2 rounded-xl border bg-muted/60 p-2",
        alvo && "ring-2 ring-canal-acento/50",
      )}
    >
      {p.renderCabecalho(coluna, p.indice)}
      {!coluna.recolhida && <Itens {...p} alvo={alvo} arrastavel={arrastavel} />}
      {!coluna.recolhida && p.renderRodape?.(coluna)}
    </section>
  );
}

function aindaDentro(atual: HTMLElement, destino: EventTarget | null): boolean {
  return destino instanceof Node && atual.contains(destino);
}

function Itens<C extends ColunaDoQuadro<unknown>>(
  p: PropsDaColuna<C> & { alvo: boolean; arrastavel: boolean },
) {
  const { coluna, arraste } = p;
  if (coluna.itens.length === 0) return p.renderVazio(p.alvo);
  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      {coluna.itens.map((item) => {
        const id = p.idDoItem(item);
        return (
          <div
            key={id}
            data-quadro-item={id}
            draggable={p.arrastavel}
            onDragStart={(evento) => {
              evento.dataTransfer?.setData("text/plain", id);
              arraste.marcar({ itemId: id, colunaId: coluna.id });
            }}
            onDragEnd={arraste.encerrar}
            className={cn(
              "min-w-0",
              p.arrastavel && "cursor-grab",
              arraste.arrastandoId === id && "opacity-40",
            )}
          >
            {p.renderCartao(item, coluna)}
          </div>
        );
      })}
    </div>
  );
}
