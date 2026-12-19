import { useEditorState, type Editor } from "@tiptap/react";
import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import {
  ErroDaSugestao,
  useSugestao,
  type AcaoDaSugestao,
} from "../api/sugestao";

const ACOES: { acao: AcaoDaSugestao; rotulo: string }[] = [
  { acao: "reescrever", rotulo: "Reescrever" },
  { acao: "resumir", rotulo: "Resumir" },
  { acao: "fortalecer", rotulo: "Fortalecer o argumento" },
];

interface Pedido {
  de: number;
  ate: number;
  original: string;
}

function mensagemDeErro(erro: Error): string {
  if (ehStatus(erro, 409)) return "A minuta não está pronta para sugestões.";
  if (ehStatus(erro, 429)) return "Muitos pedidos seguidos. Espere um minuto.";
  if (erro instanceof ErroDaSugestao && erro.status === 422) {
    return (
      erro.detalhe ??
      "Sobrou dado pessoal no trecho. Confira o texto antes de pedir."
    );
  }
  if (erro instanceof ErroDaSugestao && erro.status === 503) {
    return (
      erro.detalhe ??
      "O serviço de redação está fora agora. Tente de novo em instantes."
    );
  }
  return "Não deu para sugerir. Tente de novo.";
}

function Proposta({
  pedido,
  texto,
  aoAceitar,
  aoRecusar,
}: {
  pedido: Pedido;
  texto: string;
  aoAceitar: () => void;
  aoRecusar: () => void;
}) {
  return (
    <div className="space-y-2" aria-live="polite">
      <p className="text-xs text-muted-foreground">Original</p>
      <p className="rounded-md bg-muted p-2 text-sm line-through decoration-muted-foreground/60">
        {pedido.original}
      </p>
      <p className="text-xs text-muted-foreground">Sugerido</p>
      <p className="sugestao-proposta rounded-md p-2 text-sm">{texto}</p>
      <div className="flex gap-2">
        <Button className="h-8" onClick={aoAceitar}>
          Aceitar
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoRecusar}>
          Recusar
        </Button>
      </div>
    </div>
  );
}

// guarda o trecho pedido para trocar só ele, e só se ninguém mexeu nele no meio do caminho
function useSugestaoDoTrecho(editor: Editor, minutaId: string) {
  const sugestao = useSugestao(minutaId);
  const [pedido, setPedido] = useState<Pedido | null>(null);
  const [mudou, setMudou] = useState(false);
  const selecao = useEditorState({
    editor,
    selector: ({ editor: e }): Pedido | null => {
      const { from, to, empty } = e.state.selection;
      return empty
        ? null
        : {
            de: from,
            ate: to,
            original: e.state.doc.textBetween(from, to, "\n"),
          };
    },
  });
  function pedir(acao: AcaoDaSugestao) {
    if (selecao === null) return;
    setPedido(selecao);
    setMudou(false);
    sugestao.mutate({ trecho: selecao.original.slice(0, 8000), acao });
  }
  function fechar() {
    setPedido(null);
    sugestao.reset();
  }
  function aceitar(texto: string) {
    if (pedido === null) return;
    if (
      editor.state.doc.textBetween(pedido.de, pedido.ate, "\n") !==
      pedido.original
    ) {
      setMudou(true);
      return;
    }
    editor
      .chain()
      .focus()
      .insertContentAt(
        { from: pedido.de, to: pedido.ate },
        { type: "text", text: texto },
      )
      .run();
    fechar();
  }
  return { sugestao, pedido, mudou, selecao, pedir, fechar, aceitar };
}

function Avisos({ s }: { s: ReturnType<typeof useSugestaoDoTrecho> }) {
  return (
    <>
      {s.selecao === null && s.pedido === null && (
        <p className="text-xs text-muted-foreground">
          Selecione um trecho do texto. Nada muda sem o seu aceite.
        </p>
      )}
      {s.sugestao.isPending && (
        <p className="text-xs text-muted-foreground" aria-live="polite">
          Preparando a sugestão…
        </p>
      )}
      {s.sugestao.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDeErro(s.sugestao.error)}
        </p>
      )}
      {s.mudou && (
        <p role="alert" className="text-xs text-destructive">
          O trecho mudou depois do pedido. Selecione de novo e peça outra
          sugestão.
        </p>
      )}
    </>
  );
}

export function Sugestao({
  editor,
  minutaId,
}: {
  editor: Editor;
  minutaId: string;
}) {
  const s = useSugestaoDoTrecho(editor, minutaId);
  const texto = s.sugestao.data ?? "";
  return (
    <section aria-label="Sugestão de redação" className="space-y-2">
      <h2 className="text-[13px] font-semibold">Sugestão para o trecho</h2>
      <div className="flex flex-wrap gap-1">
        {ACOES.map((a) => (
          <Button
            key={a.acao}
            variante="contorno"
            className="h-7"
            disabled={s.selecao === null || s.sugestao.isPending}
            onClick={() => s.pedir(a.acao)}
          >
            {a.rotulo}
          </Button>
        ))}
      </div>
      <Avisos s={s} />
      {s.pedido !== null && s.sugestao.isSuccess && texto !== "" && (
        <Proposta
          pedido={s.pedido}
          texto={texto}
          aoAceitar={() => s.aceitar(texto)}
          aoRecusar={s.fechar}
        />
      )}
    </section>
  );
}
