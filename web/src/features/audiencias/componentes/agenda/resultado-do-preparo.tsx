import { useState } from "react";

import { Button } from "@/ui/button";

import type { PreparoDaAudiencia } from "../../api/preparo-ia";
import type { AudienciaDaLista } from "../../rotulos";
import { ASSINATURA, TextoDoCaco } from "../caco/texto-do-caco";
import { baixar, gerarArquivo, type Formato } from "./documento";

function useBaixar(a: AudienciaDaLista, p: PreparoDaAudiencia) {
  const [gerando, setGerando] = useState<Formato>();
  const [erro, setErro] = useState(false);
  const gerar = async (formato: Formato) => {
    setGerando(formato);
    setErro(false);
    try {
      const { blob, nome } = await gerarArquivo(a, p, formato);
      baixar(blob, nome);
    } catch {
      setErro(true);
    } finally {
      setGerando(undefined);
    }
  };
  return { gerando, erro, gerar };
}

type Baixar = ReturnType<typeof useBaixar>;

// no fim, o mesmo par de botões; o nome acessível diz onde está para não repetir o do topo
function Botoes({ b, fim = false }: { b: Baixar; fim?: boolean }) {
  const sufixo = fim ? " (fim do resultado)" : "";
  return (
    <div className="flex flex-wrap gap-2">
      <Button
        aria-label={fim ? `Baixar PDF${sufixo}` : undefined}
        className="h-8 rounded-sm bg-(--caco-royal) text-(--caco-royal-texto) hover:bg-(--caco-azul) hover:text-(--caco-azul-texto)"
        disabled={b.gerando !== undefined}
        onClick={() => void b.gerar("pdf")}
      >
        {b.gerando === "pdf" ? "Gerando PDF…" : "Baixar PDF"}
      </Button>
      <Button
        aria-label={fim ? `Baixar Word${sufixo}` : undefined}
        variante="contorno"
        className="h-8 rounded-sm border-(--caco-royal) text-(--caco-titulo) hover:bg-(--caco-claro)"
        disabled={b.gerando !== undefined}
        onClick={() => void b.gerar("docx")}
      >
        {b.gerando === "docx" ? "Gerando Word…" : "Baixar Word"}
      </Button>
    </div>
  );
}

// spec 079, cenário 7, e spec 081, item 4: o rascunho do Caco lido na tela e levado em PDF ou Word
export function ResultadoDoPreparo({ a, p }: { a: AudienciaDaLista; p: PreparoDaAudiencia }) {
  const b = useBaixar(a, p);
  return (
    <article className="caco space-y-4 rounded-md border border-(--caco-borda) bg-(--caco-fundo) px-4 py-4">
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-(--caco-borda) pb-3">
        <div>
          <p className="text-sm font-semibold text-(--caco-titulo)">Resultado do Caco</p>
          <p className="text-xs text-(--caco-suave)">{ASSINATURA}</p>
        </div>
        <Botoes b={b} />
      </header>
      <TextoDoCaco p={p} />
      <footer className="space-y-1 border-t border-(--caco-borda) pt-3">
        <Botoes b={b} fim />
        {b.erro && (
          <p role="alert" className="text-xs text-destructive">
            Não foi possível gerar o arquivo. Tente de novo.
          </p>
        )}
      </footer>
    </article>
  );
}
