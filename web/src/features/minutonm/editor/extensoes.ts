import StarterKit from "@tiptap/starter-kit";

import { MarcacaoConferir } from "./marcacao-conferir";

// só o que o .docx do servidor sabe montar (decisão 011): títulos, parágrafo, negrito, itálico, listas, desfazer
export const extensoes = [
  StarterKit.configure({
    heading: { levels: [2, 3] },
    blockquote: false,
    code: false,
    codeBlock: false,
    horizontalRule: false,
    link: false,
    strike: false,
    underline: false,
  }),
  MarcacaoConferir,
];
