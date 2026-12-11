import { Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import { Extension } from "@tiptap/react";

// texto fantasma do autocompletar (spec 066-D): só decoração, entra no documento quando o Tab aceita
type Fantasma = { posicao: number; texto: string } | null;

export const chaveDoAutocompletar = new PluginKey<Fantasma>("autocompletar");

export const Autocompletar = Extension.create({
  name: "autocompletar",
  addProseMirrorPlugins() {
    return [
      new Plugin<Fantasma>({
        key: chaveDoAutocompletar,
        state: {
          init: () => null,
          apply: (transacao, anterior) => {
            const meta = transacao.getMeta(chaveDoAutocompletar) as
              Fantasma | undefined;
            if (meta !== undefined) return meta;
            // digitar ou mover o cursor descarta
            return transacao.docChanged || transacao.selectionSet
              ? null
              : anterior;
          },
        },
        props: {
          decorations(estado) {
            const f = chaveDoAutocompletar.getState(estado);
            if (!f) return null;
            const span = document.createElement("span");
            span.className = "autocompletar-fantasma";
            span.textContent = f.texto;
            return DecorationSet.create(estado.doc, [
              Decoration.widget(f.posicao, span, { side: 1 }),
            ]);
          },
          handleKeyDown(view, evento) {
            const f = chaveDoAutocompletar.getState(view.state);
            if (!f) return false;
            if (evento.key === "Tab") {
              view.dispatch(
                view.state.tr
                  .insertText(f.texto, f.posicao)
                  .setMeta(chaveDoAutocompletar, null),
              );
              return true;
            }
            if (evento.key === "Escape") {
              view.dispatch(view.state.tr.setMeta(chaveDoAutocompletar, null));
              return true;
            }
            return false;
          },
        },
      }),
    ];
  },
});
