import { useEditorState, type Editor } from "@tiptap/react";
import { useState } from "react";

import { Button } from "@/ui/button";

import { useEu } from "../api/sugestao";
import {
  comentariosDe,
  type ComentarioNoTexto,
} from "../comentarios-do-documento";

function comentar(editor: Editor, texto: string, autor: string) {
  editor
    .chain()
    .focus()
    .setMark("comentario", {
      id: crypto.randomUUID(),
      texto: texto.trim(),
      autor,
    })
    .run();
}

function selecionar(editor: Editor, c: ComentarioNoTexto) {
  return editor.chain().focus().setTextSelection({ from: c.de, to: c.ate });
}

function NovoComentario({
  editor,
  aoFechar,
}: {
  editor: Editor;
  aoFechar: () => void;
}) {
  const [texto, setTexto] = useState("");
  const eu = useEu();
  function gravar() {
    comentar(editor, texto, eu.data?.nome ?? "");
    aoFechar();
  }
  return (
    <div className="space-y-2">
      <label
        className="block text-xs text-muted-foreground"
        htmlFor="novo-comentario"
      >
        Comentário sobre o trecho selecionado
      </label>
      <textarea
        id="novo-comentario"
        className="w-full rounded-md border border-border bg-background p-2 text-sm"
        rows={3}
        maxLength={1000}
        value={texto}
        onChange={(e) => setTexto(e.target.value)}
      />
      {eu.isError && (
        <p className="text-xs text-destructive">
          Não deu para ler seu nome; tente de novo.
        </p>
      )}
      <div className="flex gap-2">
        <Button
          className="h-8"
          disabled={texto.trim() === "" || !eu.isSuccess}
          onClick={gravar}
        >
          Comentar
        </Button>
        <Button variante="fantasma" className="h-8" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </div>
  );
}

function Item({
  c,
  editor,
  editavel,
}: {
  c: ComentarioNoTexto;
  editor: Editor;
  editavel: boolean;
}) {
  return (
    <li className="space-y-1 border-b border-border py-2 last:border-0">
      <button
        type="button"
        className="block text-left text-xs text-muted-foreground hover:text-foreground"
        onClick={() => selecionar(editor, c).run()}
      >
        “{c.trecho}”
      </button>
      <p className="text-sm">{c.texto}</p>
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span>{c.autor}</span>
        {editavel && (
          <button
            type="button"
            className="hover:text-destructive"
            onClick={() => selecionar(editor, c).unsetMark("comentario").run()}
          >
            Remover
          </button>
        )}
      </div>
    </li>
  );
}

export function Comentarios({ editor }: { editor: Editor }) {
  const [escrevendo, setEscrevendo] = useState(false);
  const estado = useEditorState({
    editor,
    selector: ({ editor: e }) => ({
      lista: comentariosDe(e.state.doc),
      selecao: !e.state.selection.empty,
      editavel: e.isEditable,
    }),
  });
  return (
    <section aria-label="Comentários" className="space-y-2">
      <div className="flex items-center justify-between">
        <h2 className="text-[13px] font-semibold">Comentários</h2>
        {estado.editavel && !escrevendo && (
          <Button
            variante="contorno"
            className="h-7"
            disabled={!estado.selecao}
            onClick={() => setEscrevendo(true)}
          >
            Comentar trecho
          </Button>
        )}
      </div>
      {escrevendo && (
        <NovoComentario editor={editor} aoFechar={() => setEscrevendo(false)} />
      )}
      {estado.lista.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Nenhum comentário. Selecione um trecho e use “Comentar trecho”.
        </p>
      ) : (
        <ul>
          {estado.lista.map((c) => (
            <Item key={c.id} c={c} editor={editor} editavel={estado.editavel} />
          ))}
        </ul>
      )}
    </section>
  );
}
