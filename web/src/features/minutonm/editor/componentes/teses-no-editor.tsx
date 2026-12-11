import { useEditorState, type Editor } from "@tiptap/react";
import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useTeses, type TeseMinuta } from "../../api/teses";
import { FormularioDaTese } from "../../componentes/formulario-da-tese";

// aba Teses do painel da minuta (spec 066-B): inserir tese no cursor e salvar o trecho selecionado como tese
export function TesesNoEditor({ editor }: { editor: Editor }) {
  const [busca, setBusca] = useState("");
  const [nova, setNova] = useState<string | null>(null);
  const selecao = useEditorState({
    editor,
    selector: ({ editor: e }) => {
      const { from, to, empty } = e.state.selection;
      return empty ? "" : e.state.doc.textBetween(from, to, "\n");
    },
  });
  const teses = useTeses("", busca);
  if (nova !== null)
    return (
      <FormularioDaTese textoInicial={nova} aoTerminar={() => setNova(null)} />
    );
  const inserir = (t: TeseMinuta) =>
    editor
      .chain()
      .focus()
      .insertContent(
        t.texto
          .split(/\n+/)
          .map((l) => ({
            type: "paragraph",
            content: l ? [{ type: "text", text: l }] : [],
          })),
      )
      .run();
  return (
    <section aria-label="Teses do escritório" className="space-y-2">
      <Button
        variante="contorno"
        className="h-8"
        disabled={selecao === ""}
        onClick={() => setNova(selecao.slice(0, 20000))}
      >
        Salvar seleção como tese
      </Button>
      <Input
        aria-label="Buscar teses"
        placeholder="Buscar por palavras"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
      />
      {teses.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível ler as teses.
        </p>
      )}
      {teses.data?.length === 0 && (
        <p className="text-xs text-muted-foreground">
          Nenhuma tese encontrada.
        </p>
      )}
      <ul className="space-y-2">
        {(teses.data ?? []).map((t) => (
          <li key={t.id} className="rounded-md border border-border p-2">
            <p className="text-sm font-medium">{t.titulo}</p>
            <p className="line-clamp-3 text-xs text-muted-foreground">
              {t.texto}
            </p>
            <Button
              variante="fantasma"
              className="mt-1 h-7"
              onClick={() => inserir(t)}
            >
              Inserir no texto
            </Button>
          </li>
        ))}
      </ul>
    </section>
  );
}
