import { useState } from "react";

import { Button } from "@/ui/button";

import type { PreparoDaAudiencia } from "../../api/preparo-ia";
import type { AudienciaDaLista } from "../../rotulos";
import { ASSINATURA, TextoDoCaco } from "../caco/texto-do-caco";
import { baixar, montarDocumento } from "./documento";

type Formato = "pdf" | "docx";

function useBaixar(a: AudienciaDaLista, p: PreparoDaAudiencia) {
  const [gerando, setGerando] = useState<Formato>();
  const [erro, setErro] = useState(false);
  const gerar = async (formato: Formato) => {
    setGerando(formato);
    setErro(false);
    try {
      const doc = montarDocumento(a, p);
      const blob =
        formato === "pdf"
          ? await (await import("./documento-pdf")).documentoEmPdf(doc)
          : await (await import("./documento-word")).documentoEmWord(doc);
      baixar(blob, `${doc.nome}.${formato}`);
    } catch {
      setErro(true);
    } finally {
      setGerando(undefined);
    }
  };
  return { gerando, erro, gerar };
}

function Botoes({ a, p }: { a: AudienciaDaLista; p: PreparoDaAudiencia }) {
  const { gerando, erro, gerar } = useBaixar(a, p);
  return (
    <div className="space-y-1">
      <div className="flex flex-wrap gap-2">
        <Button className="h-8" disabled={gerando !== undefined} onClick={() => void gerar("pdf")}>
          {gerando === "pdf" ? "Gerando PDF…" : "Baixar PDF"}
        </Button>
        <Button
          variante="contorno"
          className="h-8"
          disabled={gerando !== undefined}
          onClick={() => void gerar("docx")}
        >
          {gerando === "docx" ? "Gerando Word…" : "Baixar Word"}
        </Button>
      </div>
      {erro && (
        <p className="text-xs text-destructive">Não foi possível gerar o arquivo. Tente de novo.</p>
      )}
    </div>
  );
}

// spec 079, cenário 7, e spec 080: o rascunho do Caco lido na tela e levado em arquivo
export function ResultadoDoPreparo({ a, p }: { a: AudienciaDaLista; p: PreparoDaAudiencia }) {
  return (
    <article className="caco space-y-3 rounded-md border border-(--caco-borda) bg-(--caco-fundo) px-4 py-4">
      <p className="text-xs font-medium text-(--caco-suave)">{ASSINATURA}</p>
      <TextoDoCaco p={p} />
      <Botoes a={a} p={p} />
    </article>
  );
}
