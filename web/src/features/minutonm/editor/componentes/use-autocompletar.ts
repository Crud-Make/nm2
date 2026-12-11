import type { Editor } from "@tiptap/react";
import { useEffect, useState } from "react";

import { useSugestao } from "../api/sugestao";
import { chaveDoAutocompletar } from "../autocompletar";

const CHAVE = "minutonm.autocompletar";
const ESPERA_MS = 800;
const CONTEXTO = 2000; // caracteres antes do cursor que vão como trecho

// liga/desliga por usuário neste navegador; começa ligado
export function useAutocompletarLigado() {
  const [ligado, setLigado] = useState(
    () => localStorage.getItem(CHAVE) !== "0",
  );
  return [
    ligado,
    (v: boolean) => {
      localStorage.setItem(CHAVE, v ? "1" : "0");
      setLigado(v);
    },
  ] as const;
}

export function useAutocompletar(
  editor: Editor | null,
  minutaId: string,
  ligado: boolean,
) {
  const { mutateAsync } = useSugestao(minutaId);
  useEffect(() => {
    if (!editor || !ligado) return;
    let relogio: ReturnType<typeof setTimeout> | undefined;
    const aoMudar = () => {
      clearTimeout(relogio);
      const { $from, empty } = editor.state.selection;
      // só no fim de um parágrafo com texto
      if (
        !empty ||
        $from.parentOffset === 0 ||
        $from.parentOffset !== $from.parent.content.size
      )
        return;
      relogio = setTimeout(() => {
        const doc = editor.state.doc;
        const posicao = editor.state.selection.from;
        const trecho = doc.textBetween(
          Math.max(0, posicao - CONTEXTO),
          posicao,
          "\n",
        );
        mutateAsync({ trecho, acao: "continuar" })
          .then((texto) => {
            // o advogado seguiu digitando: a sugestão já não vale
            if (editor.isDestroyed || editor.state.doc !== doc || !texto.trim())
              return;
            const espaco = /\s$/.test(trecho) ? "" : " ";
            editor.view.dispatch(
              editor.state.tr.setMeta(chaveDoAutocompletar, {
                posicao,
                texto: espaco + texto.trim(),
              }),
            );
          })
          .catch(() => undefined); // autocompletar falho só não aparece
      }, ESPERA_MS);
    };
    editor.on("update", aoMudar);
    return () => {
      clearTimeout(relogio);
      editor.off("update", aoMudar);
    };
  }, [editor, ligado, mutateAsync]);
}
