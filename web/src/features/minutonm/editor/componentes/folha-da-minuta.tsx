import { EditorContent, type Editor } from "@tiptap/react";
import { useEffect, useState } from "react";

import { Button } from "@/ui/button";

import { useTimbrado, type Minuta } from "../api/minuta";
import { hora } from "../formatacao";
import { BarraDeFormatacao } from "./barra-de-formatacao";
import { useSalvar } from "./use-salvar";

function AvisoDeConflito({
  aoRecarregar,
  recarregando,
}: {
  aoRecarregar: () => void;
  recarregando: boolean;
}) {
  return (
    <div
      role="alert"
      className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2 text-sm"
    >
      <p>
        Outra pessoa salvou antes. Seu texto continua aqui; recarregue para salvar por cima da
        versão nova.
      </p>
      <Button variante="contorno" className="h-8" disabled={recarregando} onClick={aoRecarregar}>
        Recarregar e manter meu texto
      </Button>
    </div>
  );
}

function SituacaoDoSalvamento({
  sujo,
  salvoEm,
  erro,
}: {
  sujo: boolean;
  salvoEm: Date | null;
  erro: boolean;
}) {
  if (erro) return <span className="text-destructive">Não deu para salvar. Tente de novo.</span>;
  if (sujo) return <span>Alterações não salvas</span>;
  if (salvoEm !== null) return <span className="tabular-nums">Salvo às {hora(salvoEm)}</span>;
  return null;
}

// o .docx da minuta Molde sai do modelo, com a formatação dele, até a primeira versão salva no editor
const mantemFormatacao = (minuta: Minuta, salvoEm: Date | null) =>
  minuta.aderencia === "molde" && minuta.versaoAtual === 1 && salvoEm === null;

function Edicao({ minuta, editor }: { minuta: Minuta; editor: Editor }) {
  const [sujo, setSujo] = useState(false);
  const s = useSalvar(minuta, editor);
  useEffect(() => {
    const marcar = () => setSujo(true);
    editor.on("update", marcar);
    return () => {
      editor.off("update", marcar);
    };
  }, [editor]);
  return (
    <>
      {s.conflito && (
        <AvisoDeConflito
          aoRecarregar={() => void s.recarregarBase()}
          recarregando={s.recarregando}
        />
      )}
      {sujo && mantemFormatacao(minuta, s.salvoEm) && (
        <p role="note" className="border-b border-border px-4 py-2 text-sm text-atencao">
          Salvar no editor tira a formatação do modelo do .docx.
        </p>
      )}
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2">
        <BarraDeFormatacao editor={editor} />
        <div className="flex items-center gap-3 text-xs text-muted-foreground" aria-live="polite">
          <SituacaoDoSalvamento sujo={sujo} salvoEm={s.salvoEm} erro={s.erro} />
          <Button
            className="h-8"
            disabled={!sujo || s.salvando || s.conflito}
            onClick={() => s.enviar(() => setSujo(false))}
          >
            {s.salvando ? "Salvando" : "Salvar minuta"}
          </Button>
        </div>
      </div>
    </>
  );
}

export function FolhaDaMinuta({ minuta, editor }: { minuta: Minuta; editor: Editor }) {
  const descartada = minuta.estado === "descartada";
  const timbrado = useTimbrado();
  return (
    <div className="rounded-xl border border-border bg-card">
      {descartada ? (
        <p className="border-b border-border px-4 py-2 text-sm text-muted-foreground">
          Minuta descartada: aberta só para leitura.
        </p>
      ) : (
        <Edicao minuta={minuta} editor={editor} />
      )}
      <div className="folha-para-imprimir documento-minuta mx-auto max-w-[760px] px-8 py-6">
        {typeof timbrado.data === "string" && (
          <img
            src={timbrado.data}
            alt="Timbrado do escritório"
            className="timbrado mb-6 max-h-28 w-full object-contain"
          />
        )}
        <EditorContent editor={editor} aria-label="Texto da minuta" />
      </div>
    </div>
  );
}
