import { EditorContent, useEditor } from "@tiptap/react";
import { cn } from "cn";
import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useVersao,
  useVersoes,
  type Conteudo,
  type Versao,
} from "../api/minuta";
import { extensoes } from "../extensoes";
import { dataHora } from "../formatacao";

function LeituraDaVersao({ conteudo }: { conteudo: Conteudo }) {
  const editor = useEditor(
    { extensions: extensoes, content: conteudo, editable: false },
    [conteudo],
  );
  return <EditorContent editor={editor} className="documento-minuta" />;
}

function VersaoAberta({
  minutaId,
  numero,
}: {
  minutaId: string;
  numero: number;
}) {
  const versao = useVersao(minutaId, numero);
  if (versao.isPending) {
    return (
      <Carregando rotulo="Carregando versão">
        <Esqueleto className="h-40 w-full" />
      </Carregando>
    );
  }
  if (versao.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para abrir esta versão."
        aoTentar={() => void versao.refetch()}
      />
    );
  }
  if (versao.data.conteudo === undefined)
    return <EstadoVazio titulo="Esta versão está vazia" />;
  return <LeituraDaVersao conteudo={versao.data.conteudo} />;
}

function ListaDeVersoes({
  versoes,
  aberta,
  aoAbrir,
}: {
  versoes: Versao[];
  aberta: number | null;
  aoAbrir: (numero: number | null) => void;
}) {
  return (
    <ul className="divide-y divide-border text-sm">
      {versoes.map((v) => (
        <li key={v.numero}>
          <button
            type="button"
            aria-pressed={aberta === v.numero}
            onClick={() => aoAbrir(aberta === v.numero ? null : v.numero)}
            className={cn(
              "flex w-full items-center justify-between px-2 py-2 text-left hover:bg-pairar",
              aberta === v.numero && "bg-muted",
            )}
          >
            <span className="font-medium">Versão {v.numero}</span>
            <span className="text-muted-foreground tabular-nums">
              {dataHora(v.criadaEm)}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

export function HistoricoDeVersoes({ minutaId }: { minutaId: string }) {
  const versoes = useVersoes(minutaId);
  const [aberta, setAberta] = useState<number | null>(null);
  if (versoes.isPending) {
    return (
      <Carregando rotulo="Carregando versões">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (versoes.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para listar as versões."
        aoTentar={() => void versoes.refetch()}
      />
    );
  }
  if (versoes.data.length === 0)
    return <EstadoVazio titulo="Nenhuma versão salva ainda" />;
  return (
    <div className="space-y-4">
      <ListaDeVersoes
        versoes={versoes.data}
        aberta={aberta}
        aoAbrir={setAberta}
      />
      {aberta !== null && (
        <section
          aria-label={`Versão ${aberta}, só leitura`}
          className="border-t border-border pt-4"
        >
          <p className="mb-2 text-xs text-muted-foreground">
            Versão {aberta}, só leitura
          </p>
          <VersaoAberta minutaId={minutaId} numero={aberta} />
        </section>
      )}
    </div>
  );
}
