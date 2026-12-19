import type { ModeloDePeca } from "../api/arquivos";
import type { Aderencia, Modo } from "../api/minutas";
import { aderenciaDoModelo } from "./escolha-da-aderencia";
import { opcoesDoModo, type OpcoesDaGeracao } from "./opcoes-da-geracao";

export interface CamposDoPedido {
  titulo: string;
  instrucao: string;
  modeloId: string;
  modo: Modo;
  // "" = sem perfil; no chat não vale
  perfilId: string;
  // só vale na minuta com modelo; fora disso o pedido não manda (o back usa Rigoroso)
  aderencia: Aderencia;
  opcoes: OpcoesDaGeracao;
}

// trocar o modo volta às opções dele, tira o perfil no chat e volta a aderência ao Rigoroso
export function comModo(campos: CamposDoPedido, modo: Modo): CamposDoPedido {
  return {
    ...campos,
    modo,
    opcoes: opcoesDoModo(modo),
    perfilId: modo === "chat" ? "" : campos.perfilId,
    aderencia: "rigoroso",
  };
}

// o Molde só fica se o modelo novo aceita
export function comModelo(
  campos: CamposDoPedido,
  modelo: ModeloDePeca | undefined,
  id: string,
) {
  return {
    ...campos,
    modeloId: id,
    aderencia: aderenciaDoModelo(modelo, campos.aderencia),
  };
}

// o Molde é sempre Instantânea e sem pesquisa web (spec 056-B2 e C3)
export function comAderencia(
  campos: CamposDoPedido,
  aderencia: Aderencia,
): CamposDoPedido {
  if (aderencia !== "molde") return { ...campos, aderencia };
  const opcoes = {
    ...campos.opcoes,
    planejamento: "instantanea" as const,
    pesquisaWeb: false,
  };
  return { ...campos, aderencia, opcoes };
}
