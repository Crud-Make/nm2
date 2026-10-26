import type { Node as NoDoProseMirror } from "@tiptap/pm/model";

export interface ComentarioNoTexto {
  id: string;
  texto: string;
  autor: string;
  trecho: string;
  de: number;
  ate: number;
}

// junta os pedaços de texto com o mesmo comentário (o trecho pode atravessar negrito, itálico)
export function comentariosDe(doc: NoDoProseMirror): ComentarioNoTexto[] {
  const porId = new Map<string, ComentarioNoTexto>();
  doc.descendants((no, posicao) => {
    if (!no.isText) return;
    for (const mark of no.marks) {
      if (mark.type.name !== "comentario") continue;
      const id = String(mark.attrs.id);
      const fim = posicao + no.nodeSize;
      const atual = porId.get(id);
      if (atual === undefined) {
        porId.set(id, {
          id,
          texto: String(mark.attrs.texto),
          autor: String(mark.attrs.autor),
          trecho: no.text ?? "",
          de: posicao,
          ate: fim,
        });
      } else {
        atual.trecho += no.text ?? "";
        atual.ate = fim;
      }
    }
  });
  return [...porId.values()];
}
