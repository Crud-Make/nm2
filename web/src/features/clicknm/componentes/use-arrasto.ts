import { useState, type DragEvent } from "react";

import { useEditarNo } from "../api/arvore";
import { posicaoAoSoltar } from "../regras";

type TipoDoNo = "espaco" | "pasta" | "lista";

interface Arrastando {
  tipo: TipoDoNo;
  id: string;
  irmaos: readonly string[];
}

export interface PropsDeArraste {
  draggable: boolean;
  onDragStart: (evento: DragEvent<HTMLElement>) => void;
  onDragOver: (evento: DragEvent<HTMLElement>) => void;
  onDrop: (evento: DragEvent<HTMLElement>) => void;
  onDragEnd: () => void;
}

// arrastar nativo do HTML5 (como o quadro do funil): só entre irmãos do mesmo tipo
export function useArrasto(ligado: boolean) {
  const editar = useEditarNo();
  const [arrastando, setArrastando] = useState<Arrastando>();

  const soltarEm = (tipo: TipoDoNo, alvoId: string) => {
    if (arrastando === undefined || arrastando.tipo !== tipo) return;
    const mudanca = posicaoAoSoltar(arrastando.irmaos, arrastando.id, alvoId);
    setArrastando(undefined);
    if (mudanca === undefined) return;
    editar.mutate({ tipo, id: arrastando.id, corpo: { posicao: mudanca.posicao } });
  };

  return (tipo: TipoDoNo, id: string, irmaos: readonly string[]): PropsDeArraste => ({
    draggable: ligado,
    onDragStart: (evento) => {
      evento.stopPropagation();
      evento.dataTransfer.effectAllowed = "move";
      setArrastando({ tipo, id, irmaos });
    },
    onDragOver: (evento) => {
      if (arrastando?.tipo !== tipo || !arrastando.irmaos.includes(id)) return;
      evento.preventDefault();
      evento.stopPropagation();
    },
    onDrop: (evento) => {
      evento.preventDefault();
      evento.stopPropagation();
      soltarEm(tipo, id);
    },
    onDragEnd: () => setArrastando(undefined),
  });
}
