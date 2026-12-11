import type { Editor } from "@tiptap/react";
import { cn } from "cn";
import { useEffect, useMemo, type ReactNode } from "react";

import { marcarAlteracoes } from "../alteracoes-marcadas";
import { ChatDoDocumento } from "./chat-do-documento";
import { Citacoes } from "./citacoes";
import { TesesNoEditor } from "./teses-no-editor";
import { useChatDoDocumento, type ChatDaMinuta } from "./use-chat-do-documento";
import type { Salvamento } from "./use-salvar";

export type Aba = "revisao" | "chat" | "citacoes" | "teses";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "revisao", rotulo: "Revisão" },
  { aba: "chat", rotulo: "Chat do documento" },
  { aba: "citacoes", rotulo: "Citações" },
  { aba: "teses", rotulo: "Teses" },
];

// as pendentes da versão em que o texto da tela se baseia ficam marcadas no texto, com o painel aberto ou não
function useMarcasNoTexto(editor: Editor, chat: ChatDaMinuta, versao: number) {
  const pendentes = useMemo(
    () =>
      (chat.alteracoes.data ?? []).filter(
        (a) => a.estado === "pendente" && a.versaoBase === versao,
      ),
    [chat.alteracoes.data, versao],
  );
  useEffect(() => {
    marcarAlteracoes(editor, pendentes);
  }, [editor, pendentes]);
  return pendentes.length;
}

function Abas(p: {
  aba: Aba;
  aoTrocar: (aba: Aba) => void;
  pendentes: number;
}) {
  return (
    <div role="tablist" className="flex border-b border-border px-1">
      {ABAS.map((a) => (
        <button
          key={a.aba}
          type="button"
          role="tab"
          aria-selected={p.aba === a.aba}
          onClick={() => p.aoTrocar(a.aba)}
          className={cn(
            "-mb-px border-b-2 px-2.5 py-2 text-[13px] hover:text-foreground",
            p.aba === a.aba
              ? "border-canal-acento font-medium text-foreground"
              : "border-transparent text-muted-foreground",
          )}
        >
          {a.rotulo}
          {a.aba === "chat" && p.pendentes > 0 && (
            <span className="ml-1 text-atencao tabular-nums">
              {p.pendentes}
            </span>
          )}
        </button>
      ))}
    </div>
  );
}

export function PainelLateral(p: {
  minutaId: string;
  editor: Editor;
  salvamento: Salvamento;
  revisao: ReactNode;
  aba: Aba;
  aoTrocar: (aba: Aba) => void;
}) {
  const { aba } = p;
  const chat = useChatDoDocumento(p.minutaId);
  const pendentes = useMarcasNoTexto(p.editor, chat, p.salvamento.versaoBase);
  return (
    <aside
      aria-label="Painel da minuta"
      className="rounded-xl border border-border bg-card"
    >
      <Abas aba={aba} aoTrocar={p.aoTrocar} pendentes={pendentes} />
      <div role="tabpanel" className="space-y-4 p-3">
        {aba === "revisao" && p.revisao}
        {aba === "chat" && (
          <ChatDoDocumento
            minutaId={p.minutaId}
            chat={chat}
            salvamento={p.salvamento}
          />
        )}
        {aba === "citacoes" && (
          <Citacoes minutaId={p.minutaId} salvamento={p.salvamento} />
        )}
        {aba === "teses" && <TesesNoEditor editor={p.editor} />}
      </div>
    </aside>
  );
}
