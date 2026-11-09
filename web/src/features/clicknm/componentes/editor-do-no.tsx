import { cn } from "cn";

import type { No } from "../api/tipos";
import { nomeDoNo, type Acao } from "./acoes";
import { CabecalhoDoCadastro } from "./cadastros/partes-do-cadastro";
import { EditorDeStatus } from "./editor-de-status";
import { FuncoesDoNo } from "./funcoes-do-no";

type Aba = "status" | "funcoes";

interface Props {
  no: No;
  aba: Aba;
  aoAgir: (acao: Acao) => void;
  aoFechar: () => void;
}

// o editor do nó (A1) com as abas Status e Funções (055-A2)
export function EditorDoNo({ no, aba, aoAgir, aoFechar }: Props) {
  return (
    <div className="flex flex-col gap-4">
      <div role="tablist" aria-label={`Configurar ${nomeDoNo(no)}`} className="flex gap-1 border-b">
        <AbaDoEditor
          rotulo="Status"
          ativa={aba === "status"}
          aoAbrir={() => aoAgir({ tipo: "status", no })}
        />
        <AbaDoEditor
          rotulo="Funções"
          ativa={aba === "funcoes"}
          aoAbrir={() => aoAgir({ tipo: "funcoes", no })}
        />
      </div>
      {aba === "status" ? (
        <EditorDeStatus no={no} aoFechar={aoFechar} />
      ) : (
        <section aria-label={`Funções de ${nomeDoNo(no)}`} className="flex max-w-xl flex-col gap-4">
          <CabecalhoDoCadastro titulo={`Funções de ${nomeDoNo(no)}`} aoFechar={aoFechar} />
          <FuncoesDoNo no={no} />
        </section>
      )}
    </div>
  );
}

function AbaDoEditor(p: { rotulo: string; ativa: boolean; aoAbrir: () => void }) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={p.ativa}
      onClick={p.aoAbrir}
      className={cn(
        "-mb-px h-8 border-b-2 border-transparent px-3 text-[13px] text-texto-2 hover:text-foreground",
        p.ativa && "border-foreground font-medium text-foreground",
      )}
    >
      {p.rotulo}
    </button>
  );
}
