import { Mark, mergeAttributes } from "@tiptap/react";

function atributo(nome: string) {
  return {
    default: "",
    parseHTML: (el: HTMLElement) => el.getAttribute(`data-${nome}`) ?? "",
    renderHTML: (attrs: Record<string, string>) => ({
      [`data-${nome}`]: attrs[nome],
    }),
  };
}

// nota do advogado presa a um trecho; fica no documento e não vai para o .docx
export const Comentario = Mark.create({
  name: "comentario",
  inclusive: false,
  addAttributes() {
    return {
      id: atributo("id"),
      texto: atributo("texto"),
      autor: atributo("autor"),
    };
  },
  parseHTML() {
    return [{ tag: "span[data-comentario]" }];
  },
  renderHTML({ HTMLAttributes }) {
    return [
      "span",
      mergeAttributes(HTMLAttributes, {
        "data-comentario": "",
        class: "comentario",
      }),
      0,
    ];
  },
});
