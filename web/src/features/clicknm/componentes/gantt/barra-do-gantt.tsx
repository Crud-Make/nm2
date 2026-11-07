import { cn } from "cn";
import { useEffect, useRef, useState, type MouseEvent } from "react";

import type { TarefaNaLista } from "../../api/tipos";
import { formatarData } from "../../datas";
import type { Trecho } from "./escala";
import { ALTURA_DA_LINHA } from "./fundo-do-gantt";

interface Props {
  tarefa: TarefaNaLista;
  trecho: Trecho;
  linha: number;
  inicio: number;
  pxPorDia: number;
  aoSoltar: (dias: number, soPrazo: boolean) => void;
  aoAbrir: () => void;
}

interface Arraste {
  x0: number;
  dx: number;
  soPrazo: boolean;
}

// arrastar mede em dias inteiros; o clique (ou Enter na barra focada) abre a tarefa, menos logo depois de um
// arraste que mudou a data; os listeners da janela saem ao soltar e no unmount
function useArrasteDaBarra(pxPorDia: number, p: Pick<Props, "aoSoltar" | "aoAbrir">) {
  const [arraste, setArraste] = useState<Arraste | null>(null);
  const arrastou = useRef(false);
  const tirar = useRef<() => void>(undefined);
  useEffect(() => () => tirar.current?.(), []);
  const comecar = (e: MouseEvent, soPrazo: boolean) => {
    e.preventDefault();
    e.stopPropagation();
    const x0 = e.clientX;
    setArraste({ x0, dx: 0, soPrazo });
    const mover = (ev: globalThis.MouseEvent) => setArraste({ x0, dx: ev.clientX - x0, soPrazo });
    const soltar = (ev: globalThis.MouseEvent) => {
      tirar.current?.();
      setArraste(null);
      const dias = Math.round((ev.clientX - x0) / pxPorDia);
      arrastou.current = dias !== 0 && !soPrazo;
      if (dias !== 0) p.aoSoltar(dias, soPrazo);
    };
    tirar.current = () => {
      window.removeEventListener("mousemove", mover);
      window.removeEventListener("mouseup", soltar);
      tirar.current = undefined;
    };
    window.addEventListener("mousemove", mover);
    window.addEventListener("mouseup", soltar);
  };
  const abrir = () => {
    if (!arrastou.current) p.aoAbrir();
    arrastou.current = false;
  };
  return { arraste, comecar, abrir };
}

function rotulo(t: TarefaNaLista, marco: boolean) {
  const prazo = formatarData(t.prazo ?? t.inicio, false);
  if (marco) return `${t.descricao}, marco em ${prazo}`;
  return `${t.descricao}, de ${formatarData(t.inicio, false)} a ${prazo}`;
}

// durante o arraste a barra anda (ou a ponta estica) junto com o mouse
function posicao(trecho: Trecho, inicio: number, pxPorDia: number, arraste: Arraste | null) {
  const desloca = arraste?.dx ?? 0;
  const soPrazo = arraste?.soPrazo === true;
  return {
    x: (trecho.de - inicio) * pxPorDia + (soPrazo ? 0 : desloca),
    largura: (trecho.ate - trecho.de + 1) * pxPorDia + (soPrazo ? desloca : 0),
  };
}

export function BarraDoGantt({ tarefa, trecho, linha, inicio, pxPorDia, ...p }: Props) {
  const { arraste, comecar, abrir } = useArrasteDaBarra(pxPorDia, p);
  const { x, largura } = posicao(trecho, inicio, pxPorDia, arraste);
  const topo = linha * ALTURA_DA_LINHA;
  if (trecho.marco) {
    return (
      <button
        type="button"
        aria-label={rotulo(tarefa, true)}
        data-marco=""
        onMouseDown={(e) => comecar(e, false)}
        onClick={abrir}
        className="absolute size-3 rotate-45 cursor-grab border border-canal-acento bg-canal-acento"
        style={{ left: x + pxPorDia / 2 - 6, top: topo + ALTURA_DA_LINHA / 2 - 6 }}
      />
    );
  }
  return (
    <div
      className={cn("absolute flex h-5 items-center", arraste !== null && "opacity-80")}
      style={{ left: x, width: Math.max(largura, pxPorDia), top: topo + 8 }}
    >
      <button
        type="button"
        aria-label={rotulo(tarefa, false)}
        onMouseDown={(e) => comecar(e, false)}
        onClick={abrir}
        className="h-full min-w-0 flex-1 cursor-grab truncate rounded-sm bg-canal-acento-suave px-1.5 text-left text-xs text-canal-acento-texto"
      >
        {tarefa.descricao}
      </button>
      <span
        role="separator"
        aria-label={`Mudar o prazo de ${tarefa.descricao}`}
        onMouseDown={(e) => comecar(e, true)}
        className="h-full w-1.5 shrink-0 cursor-ew-resize rounded-r-sm bg-canal-acento"
      />
    </div>
  );
}
