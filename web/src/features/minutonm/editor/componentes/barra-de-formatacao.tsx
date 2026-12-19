import { useEditorState, type Editor } from "@tiptap/react";
import { cn } from "cn";
import type { ReactNode } from "react";

import { OuvirMinuta } from "./ouvir-minuta";

interface BotaoProps {
  rotulo: string;
  ativo?: boolean;
  desabilitado?: boolean;
  aoClicar: () => void;
  children: ReactNode;
}

function Botao({
  rotulo,
  ativo = false,
  desabilitado = false,
  aoClicar,
  children,
}: BotaoProps) {
  return (
    <button
      type="button"
      aria-label={rotulo}
      title={rotulo}
      aria-pressed={ativo}
      disabled={desabilitado}
      onClick={aoClicar}
      className={cn(
        "h-8 min-w-8 rounded-md px-2 text-sm text-texto-2 hover:bg-pairar disabled:opacity-40",
        ativo && "bg-muted text-foreground",
      )}
    >
      {children}
    </button>
  );
}

type Cadeia = ReturnType<Editor["chain"]>;
interface Acao {
  rotulo: string;
  texto: ReactNode;
  ativo?: (e: Editor) => boolean;
  pode?: (e: Editor) => boolean;
  fazer: (c: Cadeia) => Cadeia;
}

// null separa os grupos
const ACOES: (Acao | null)[] = [
  {
    rotulo: "Título",
    texto: "T1",
    ativo: (e) => e.isActive("heading", { level: 1 }),
    fazer: (c) => c.toggleHeading({ level: 1 }),
  },
  {
    rotulo: "Subtítulo",
    texto: "T2",
    ativo: (e) => e.isActive("heading", { level: 2 }),
    fazer: (c) => c.toggleHeading({ level: 2 }),
  },
  {
    rotulo: "Parágrafo",
    texto: "¶",
    ativo: (e) => e.isActive("paragraph"),
    fazer: (c) => c.setParagraph(),
  },
  null,
  {
    rotulo: "Negrito",
    texto: <b>N</b>,
    ativo: (e) => e.isActive("bold"),
    fazer: (c) => c.toggleBold(),
  },
  {
    rotulo: "Itálico",
    texto: <i>I</i>,
    ativo: (e) => e.isActive("italic"),
    fazer: (c) => c.toggleItalic(),
  },
  {
    rotulo: "Destacar trecho",
    texto: <mark className="destaque px-0.5">Destaque</mark>,
    ativo: (e) => e.isActive("destaque"),
    fazer: (c) => c.toggleMark("destaque"),
  },
  {
    rotulo: "Quadro-resumo",
    texto: "Quadro",
    ativo: (e) => e.isActive("quadroResumo"),
    fazer: (c) => c.toggleWrap("quadroResumo"),
  },
  null,
  {
    rotulo: "Lista com marcadores",
    texto: "• Lista",
    ativo: (e) => e.isActive("bulletList"),
    fazer: (c) => c.toggleBulletList(),
  },
  {
    rotulo: "Lista numerada",
    texto: "1. Lista",
    ativo: (e) => e.isActive("orderedList"),
    fazer: (c) => c.toggleOrderedList(),
  },
  null,
  {
    rotulo: "Inserir tabela",
    texto: "Tabela",
    pode: (e) => !e.isActive("table"),
    fazer: (c) => c.insertTable({ rows: 3, cols: 3, withHeaderRow: true }),
  },
  {
    rotulo: "Inserir linha abaixo",
    texto: "+ Linha",
    pode: (e) => e.can().addRowAfter(),
    fazer: (c) => c.addRowAfter(),
  },
  {
    rotulo: "Remover linha",
    texto: "− Linha",
    pode: (e) => e.can().deleteRow(),
    fazer: (c) => c.deleteRow(),
  },
  {
    rotulo: "Inserir coluna à direita",
    texto: "+ Coluna",
    pode: (e) => e.can().addColumnAfter(),
    fazer: (c) => c.addColumnAfter(),
  },
  {
    rotulo: "Remover coluna",
    texto: "− Coluna",
    pode: (e) => e.can().deleteColumn(),
    fazer: (c) => c.deleteColumn(),
  },
  {
    rotulo: "Remover tabela",
    texto: "Tirar tabela",
    pode: (e) => e.can().deleteTable(),
    fazer: (c) => c.deleteTable(),
  },
  null,
  {
    rotulo: "Desfazer",
    texto: "Desfazer",
    pode: (e) => e.can().undo(),
    fazer: (c) => c.undo(),
  },
  {
    rotulo: "Refazer",
    texto: "Refazer",
    pode: (e) => e.can().redo(),
    fazer: (c) => c.redo(),
  },
];

export function BarraDeFormatacao({ editor }: { editor: Editor }) {
  // relê ativo/pode a cada transação para os botões acompanharem o cursor
  const estado = useEditorState({
    editor,
    selector: ({ editor: e }) =>
      ACOES.map((a) =>
        a === null
          ? null
          : { ativo: a.ativo?.(e) ?? false, pode: a.pode?.(e) ?? true },
      ),
  });
  return (
    <div
      role="toolbar"
      aria-label="Formatação"
      className="flex flex-wrap items-center gap-0.5"
    >
      {ACOES.map((acao, i) => {
        const atual = estado[i];
        if (acao === null || atual === null || atual === undefined) {
          return (
            <span key={i} aria-hidden className="mx-1 h-5 w-px bg-border" />
          );
        }
        return (
          <Botao
            key={acao.rotulo}
            rotulo={acao.rotulo}
            ativo={atual.ativo}
            desabilitado={!atual.pode}
            aoClicar={() => acao.fazer(editor.chain().focus()).run()}
          >
            {acao.texto}
          </Botao>
        );
      })}
      <span aria-hidden className="mx-1 h-5 w-px bg-border" />
      <OuvirMinuta editor={editor} />
    </div>
  );
}
