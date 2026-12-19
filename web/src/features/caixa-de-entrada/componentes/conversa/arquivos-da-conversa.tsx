import { useState } from "react";

import { enderecoDaMidia } from "../../api/midia";
import { useArquivosDaConversa, type AbaDeArquivos } from "../../api/arquivos";
import { dataEHoraDoEscritorio } from "../../formatacao";

const ABAS: { valor: AbaDeArquivos; rotulo: string }[] = [
  { valor: "arquivo", rotulo: "Arquivos" },
  { valor: "link", rotulo: "Links" },
  { valor: "documento", rotulo: "Documentos" },
];

const NOME_DO_TIPO: Record<string, string> = {
  imagem: "Imagem",
  video: "Vídeo",
  audio: "Áudio",
  documento: "Documento",
};

// arquivos, links e documentos trocados com o cliente, em abas (NM ONE PainelInfoConversa)
export function ArquivosDaConversa({ conversaId }: { conversaId: string }) {
  const [aberto, setAberto] = useState(false);
  return (
    <div className="relative hidden md:block">
      <button
        type="button"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className="inline-flex h-9 items-center rounded-lg border px-3 text-sm font-medium hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        Arquivos
      </button>
      {aberto && <Painel conversaId={conversaId} />}
    </div>
  );
}

function Painel({ conversaId }: { conversaId: string }) {
  const [aba, setAba] = useState<AbaDeArquivos>("arquivo");
  return (
    <div className="absolute right-0 z-20 mt-2 w-80 rounded-lg border bg-card p-3 shadow-lg">
      <div role="tablist" className="mb-2 flex gap-1">
        {ABAS.map((a) => (
          <button
            key={a.valor}
            type="button"
            role="tab"
            aria-selected={aba === a.valor}
            onClick={() => setAba(a.valor)}
            className="rounded-md px-2 py-1 text-xs font-medium text-muted-foreground aria-selected:bg-pairar aria-selected:text-foreground"
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      <Lista conversaId={conversaId} aba={aba} />
    </div>
  );
}

function Lista({ conversaId, aba }: { conversaId: string; aba: AbaDeArquivos }) {
  const q = useArquivosDaConversa(conversaId, aba);
  if (q.isPending)
    return (
      <p role="status" className="text-xs text-muted-foreground">
        Carregando
      </p>
    );
  if (q.isError)
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar.
      </p>
    );
  if (q.data.length === 0)
    return <p className="text-xs text-muted-foreground">Nada trocado nesta conversa ainda.</p>;
  return (
    <ul className="max-h-72 space-y-1 overflow-y-auto">
      {q.data.map((i, n) => {
        const link = i.url ?? enderecoDaMidia(i.mensagemId, true);
        const nome = i.url ?? i.midia?.nomeArquivo ?? NOME_DO_TIPO[i.tipo] ?? i.tipo;
        return (
          <li key={`${i.mensagemId}-${n}`}>
            <a
              href={link}
              target={i.url ? "_blank" : undefined}
              rel={i.url ? "noopener noreferrer" : undefined}
              className="block rounded-md px-1 py-1 hover:bg-pairar"
            >
              <span className="block truncate text-xs">{nome}</span>
              <span className="block text-[10px] text-muted-foreground">
                {i.direcao === "recebida" ? "Cliente" : "Escritório"} ·{" "}
                {dataEHoraDoEscritorio(i.enviadaEm)}
              </span>
            </a>
          </li>
        );
      })}
    </ul>
  );
}
