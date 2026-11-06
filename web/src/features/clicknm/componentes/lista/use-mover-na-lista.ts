import { useState } from "react";

import type { TarefaNaLista } from "../../api/tipos";
import { useMoverTarefa } from "../../api/visualizacoes";
import { posicaoAoSoltar } from "../../regras";
import type { Arraste } from "./linha-da-lista";

interface Arrastando {
  id: string;
  grupo: string;
}

// o PUT lugar serve aos dois: o seletor de status da linha e o arrastar da ordem manual
// (HTML5 nativo, dentro do mesmo grupo de status, com a posição em índice fracionário)
export function useMoverNaLista(ligado: boolean) {
  const mover = useMoverTarefa();
  const [arrastando, setArrastando] = useState<Arrastando>();

  const arraste = (tarefa: TarefaNaLista, grupo: string, ids: readonly string[]) => {
    if (!ligado) return undefined;
    const doMesmoGrupo = arrastando?.grupo === grupo;
    const props: Arraste = {
      draggable: true,
      onDragStart: () => setArrastando({ id: tarefa.id, grupo }),
      onDragOver: (e) => {
        if (doMesmoGrupo) e.preventDefault();
      },
      onDrop: (e) => {
        e.preventDefault();
        setArrastando(undefined);
        if (arrastando === undefined || !doMesmoGrupo) return;
        const mudanca = posicaoAoSoltar(ids, arrastando.id, tarefa.id);
        if (mudanca === undefined) return;
        mover.mutate({
          tarefaId: arrastando.id,
          statusId: tarefa.statusId,
          posicao: mudanca.posicao,
        });
      },
    };
    return props;
  };

  const mudarStatus = (tarefaId: string, statusId: string) => mover.mutate({ tarefaId, statusId });

  return { arraste, mudarStatus, erro: mover.error };
}
