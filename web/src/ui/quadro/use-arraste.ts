import { useRef, useState } from "react";

export interface Arrastado {
  itemId: string;
  colunaId: string;
}

// arrastar nativo do HTML5: guarda o item em arraste e a coluna sob o ponteiro
export function useArraste() {
  const emArraste = useRef<Arrastado | null>(null);
  const [arrastandoId, setArrastandoId] = useState<string | null>(null);
  const [alvoId, setAlvoId] = useState<string | null>(null);
  const marcar = (arrastado: Arrastado | null) => {
    emArraste.current = arrastado;
    setArrastandoId(arrastado?.itemId ?? null);
    if (arrastado === null) setAlvoId(null);
  };
  // o dragend pode chegar antes do drop; o microtask deixa o drop ler o item
  const encerrar = () => queueMicrotask(() => marcar(null));
  return { emArraste, arrastandoId, alvoId, setAlvoId, marcar, encerrar };
}

export type Arraste = ReturnType<typeof useArraste>;
