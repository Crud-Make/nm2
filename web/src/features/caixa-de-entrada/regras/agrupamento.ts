import type { Mensagem } from "@/api/tipos";

import { inicioDoDia } from "../formatacao";

export interface MensagemNoHistorico {
  mensagem: Mensagem;
  // primeira do dia: o histórico mostra o separador antes dela
  abreODia: boolean;
  inicioDoGrupo: boolean;
}

function mesmoDia(a: Mensagem, b: Mensagem): boolean {
  return (
    inicioDoDia(new Date(a.enviadaEm)) === inicioDoDia(new Date(b.enviadaEm))
  );
}

// mensagens seguidas do mesmo lado e do mesmo dia formam um grupo; a lista chega da mais antiga à mais recente
export function organizarHistorico(
  mensagens: Mensagem[],
): MensagemNoHistorico[] {
  return mensagens.map((mensagem, i) => {
    const anterior = mensagens[i - 1];
    return {
      mensagem,
      abreODia: anterior === undefined || !mesmoDia(anterior, mensagem),
      inicioDoGrupo:
        anterior === undefined ||
        anterior.direcao !== mensagem.direcao ||
        !mesmoDia(anterior, mensagem),
    };
  });
}
