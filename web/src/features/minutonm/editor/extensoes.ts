import { TableKit } from "@tiptap/extension-table";
import StarterKit from "@tiptap/starter-kit";

import { AlteracoesMarcadas } from "./alteracoes-marcadas";
import { Autocompletar } from "./autocompletar";
import { Comentario } from "./comentario";
import { MarcacaoConferir } from "./marcacao-conferir";
import { Destaque, QuadroResumo } from "./visual-law";

// só o que o .docx do servidor sabe montar (decisão 011); a IA gera títulos de nível 1 a 3
export const extensoes = [
  StarterKit.configure({
    heading: { levels: [1, 2, 3] },
    blockquote: false,
    code: false,
    codeBlock: false,
    horizontalRule: false,
    link: false,
    strike: false,
    underline: false,
  }),
  TableKit.configure({ table: { resizable: false } }),
  Comentario,
  MarcacaoConferir,
  AlteracoesMarcadas,
  Autocompletar,
  QuadroResumo,
  Destaque,
];
