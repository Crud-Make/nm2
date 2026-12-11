import type { Editor } from "@tiptap/react";

import { Button } from "@/ui/button";

import { useSugestao } from "../api/sugestao";
import { linhaDoTempoDe, quadroDe } from "../visual-law";

// a IA lê a minuta inteira (até 8.000 caracteres) e o bloco entra onde está o cursor; desfazer tira
export function VisualLawIA({
  editor,
  minutaId,
}: {
  editor: Editor;
  minutaId: string;
}) {
  const sugestao = useSugestao(minutaId);
  const semFatos =
    sugestao.isSuccess &&
    sugestao.variables.acao === "linha_do_tempo" &&
    linhaDoTempoDe(sugestao.data) === null;
  const erro = sugestao.isError;
  function gerar(acao: "quadro_resumo" | "linha_do_tempo") {
    const trecho = editor.getText().slice(0, 8000);
    if (trecho.trim() === "") return;
    sugestao.mutate(
      { trecho, acao },
      {
        onSuccess: (resposta) => {
          const bloco =
            acao === "quadro_resumo"
              ? quadroDe(resposta)
              : linhaDoTempoDe(resposta);
          if (bloco !== null)
            editor
              .chain()
              .focus()
              .insertContentAt(editor.state.selection.to, bloco)
              .run();
        },
      },
    );
  }
  return (
    <section aria-label="Visual Law" className="space-y-2">
      <h2 className="text-[13px] font-semibold">Visual Law</h2>
      <div className="flex flex-wrap gap-1">
        <Button
          variante="contorno"
          className="h-7"
          disabled={sugestao.isPending}
          onClick={() => gerar("quadro_resumo")}
        >
          Gerar quadro-resumo
        </Button>
        <Button
          variante="contorno"
          className="h-7"
          disabled={sugestao.isPending}
          onClick={() => gerar("linha_do_tempo")}
        >
          Gerar linha do tempo
        </Button>
      </div>
      {sugestao.isPending && (
        <p className="text-xs text-muted-foreground" aria-live="polite">
          Lendo a minuta…
        </p>
      )}
      {semFatos && (
        <p className="text-xs text-muted-foreground">
          A minuta não tem fato com data.
        </p>
      )}
      {erro && (
        <p role="alert" className="text-xs text-destructive">
          Não deu para gerar agora. Tente de novo.
        </p>
      )}
    </section>
  );
}
