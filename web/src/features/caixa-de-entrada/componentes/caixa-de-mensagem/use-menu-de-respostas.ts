import { useState, type KeyboardEvent } from "react";

import {
  useRespostasRapidas,
  type RespostaRapida,
} from "../../api/respostas-rapidas";
import { filtrarRespostas, termoDoMenu } from "../../regras/resposta-rapida";

// menu "/" sobre o campo: abre pelo texto, filtra e anda com setas, Enter escolhe, Esc fecha (spec 059, regras 1 e 2)
export function useMenuDeRespostas(
  texto: string,
  aoEscolher: (resposta: RespostaRapida) => void,
) {
  const termo = termoDoMenu(texto);
  // Esc fecha para aquele texto; digitar de novo reabre
  const [fechadoEm, setFechadoEm] = useState<string | null>(null);
  const [ativo, setAtivo] = useState({ termo: "", indice: 0 });
  const aberto = termo !== null && fechadoEm !== texto;
  const consulta = useRespostasRapidas(aberto);
  const opcoes =
    aberto && consulta.data !== undefined
      ? filtrarRespostas(consulta.data, termo)
      : [];
  const indice =
    ativo.termo === termo ? Math.min(ativo.indice, opcoes.length - 1) : 0;

  function mover(passo: number) {
    if (opcoes.length === 0 || termo === null) return;
    setAtivo({
      termo,
      indice: (indice + passo + opcoes.length) % opcoes.length,
    });
  }
  // true quando a tecla foi do menu e o campo não deve tratá-la
  function teclar(evento: KeyboardEvent): boolean {
    if (!aberto) return false;
    if (evento.key === "ArrowDown") mover(1);
    else if (evento.key === "ArrowUp") mover(-1);
    else if (evento.key === "Escape") setFechadoEm(texto);
    else if (evento.key === "Enter" && !evento.shiftKey) {
      const escolhida = opcoes[indice];
      if (escolhida !== undefined) aoEscolher(escolhida);
    } else return false;
    return true;
  }
  return { aberto, consulta, opcoes, indice, teclar };
}

export type MenuDeRespostas = ReturnType<typeof useMenuDeRespostas>;
