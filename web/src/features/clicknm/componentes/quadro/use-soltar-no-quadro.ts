import { useState } from "react";

import type { Soltura } from "@/ui/quadro/quadro";

import { useMudarPrioridade } from "../../api/quadro";
import { useMoverTarefa } from "../../api/visualizacoes";
import {
  acaoDoSoltar,
  deslocar,
  type Agrupamento,
  type ColunaDaTarefa,
  type Deslocamento,
} from "./regras-do-quadro";

const ERRO_AO_MOVER =
  "Não foi possível mover a tarefa. Ela voltou para onde estava; tente de novo.";

// otimista: o deslocamento vale na tela até a releitura; no erro sai e a tarefa volta
export function useSoltarNoQuadro(agrupamento: Agrupamento, ordemManual: boolean) {
  const mover = useMoverTarefa();
  const mudarPrioridade = useMudarPrioridade();
  const [pendentes, setPendentes] = useState<readonly Deslocamento[]>([]);
  const [erro, setErro] = useState<string>();

  const aplicar = (colunas: readonly ColunaDaTarefa[]) => pendentes.reduce(deslocar, [...colunas]);

  const soltar = (colunas: readonly ColunaDaTarefa[], soltura: Soltura) => {
    const plano = acaoDoSoltar(agrupamento, soltura, colunas, ordemManual);
    if (plano === undefined) return;
    const { acao, deslocamento } = plano;
    setErro(undefined);
    setPendentes((antes) => [...antes, deslocamento]);
    const tirar = () => setPendentes((antes) => antes.filter((d) => d.id !== deslocamento.id));
    // mutateAsync: o callback do mutate só dispara no último pedido, e cada arraste tira o seu
    const pedido =
      acao.tipo === "status"
        ? mover.mutateAsync(acao.movimento)
        : mudarPrioridade.mutateAsync({ tarefaId: acao.tarefaId, prioridade: acao.prioridade });
    void pedido.catch(() => setErro(ERRO_AO_MOVER)).finally(tirar);
  };

  return { aplicar, soltar, erro };
}
