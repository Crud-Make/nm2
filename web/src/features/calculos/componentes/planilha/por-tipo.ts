import type { ComponentType } from "react";

import type { TipoDoCampo } from "../../api/planilha";
import {
  CampoBooleano,
  CampoData,
  CampoDecimal,
  CampoInteiro,
  CampoMes,
  CampoMoeda,
  CampoOpcao,
  CampoPercentual,
  CampoTexto,
  type PropsDoCampo,
} from "./campos-do-calculo";

// um componente por tipo simples do catálogo; a lista tem o seu próprio (lista-do-calculo.tsx)
export const POR_TIPO: Record<Exclude<TipoDoCampo, "lista">, ComponentType<PropsDoCampo>> = {
  texto: CampoTexto,
  inteiro: CampoInteiro,
  decimal: CampoDecimal,
  moeda: CampoMoeda,
  percentual: CampoPercentual,
  data: CampoData,
  mes: CampoMes,
  booleano: CampoBooleano,
  opcao: CampoOpcao,
};
