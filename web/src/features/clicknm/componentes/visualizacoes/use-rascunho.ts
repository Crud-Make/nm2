import { useEffect, useState } from "react";

import {
  useEditarVisualizacao,
  type ConfigVisualizacao,
  type Visualizacao,
} from "../../api/visualizacoes";
import { configDaConsulta, mudouDe } from "./config";

const ESPERA_DO_SALVAR_SOZINHO = 800;

// a config mudada e não salva fica local; a consulta usa ela. Salvar sozinho grava logo depois de parar de mexer
export function useRascunho(vis: Visualizacao) {
  const [config, setConfig] = useState<ConfigVisualizacao>(vis.config);
  const editar = useEditarVisualizacao();
  const mudou = mudouDe(config, vis.config);
  const sozinho = vis.salvarSozinho && vis.podeEditar;
  const { mutate } = editar;

  useEffect(() => {
    if (!sozinho || !mudou) return;
    const relogio = setTimeout(
      () => mutate({ id: vis.id, config: configDaConsulta(config) }),
      ESPERA_DO_SALVAR_SOZINHO,
    );
    return () => clearTimeout(relogio);
  }, [sozinho, mudou, config, vis.id, mutate]);

  return {
    config,
    mudar: setConfig,
    mudou,
    sozinho,
    salvar: () => editar.mutate({ id: vis.id, config: configDaConsulta(config) }),
    descartar: () => setConfig(vis.config),
    editar,
  };
}

export type Rascunho = ReturnType<typeof useRascunho>;
