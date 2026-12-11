import type { Node as NoDoProseMirror } from "@tiptap/pm/model";
import { Plugin } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import { Extension } from "@tiptap/react";

// "[CONFERIR: motivo]" da geração e "[CONFERIR]" da conferência de citações
const MARCACAO = /\[CONFERIR(?::[^\]]*)?\]/g;

// só destaca na tela: a marcação continua texto comum no documento e no .docx
function decorar(doc: NoDoProseMirror): DecorationSet {
  const decoracoes: Decoration[] = [];
  doc.descendants((no, posicao) => {
    if (!no.isText || no.text === undefined) return;
    for (const achado of no.text.matchAll(MARCACAO)) {
      const inicio = posicao + achado.index;
      decoracoes.push(
        Decoration.inline(inicio, inicio + achado[0].length, {
          class: "marcacao-conferir",
        }),
      );
    }
  });
  return DecorationSet.create(doc, decoracoes);
}

export const MarcacaoConferir = Extension.create({
  name: "marcacaoConferir",
  addProseMirrorPlugins() {
    return [
      new Plugin({
        state: {
          init: (_, estado) => decorar(estado.doc),
          apply: (transacao, anterior) =>
            transacao.docChanged ? decorar(transacao.doc) : anterior,
        },
        props: {
          decorations(estado) {
            return this.getState(estado);
          },
        },
      }),
    ];
  },
});
