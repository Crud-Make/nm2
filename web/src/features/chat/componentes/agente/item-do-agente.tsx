import { cn } from "cn";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";

import { useConversaDoAgente, useNovaConversaDoAgente } from "../../api/agente";
import type { ConversaChat } from "../../api/chat";
import { NOME_DO_AGENTE } from "./bolha-do-agente";

function Item(p: { naoLidas: number; aberta: boolean; aoAbrir: () => void }) {
  return (
    <button
      type="button"
      aria-current={p.aberta ? "true" : undefined}
      onClick={p.aoAbrir}
      className={cn(
        "flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left hover:bg-muted/60",
        p.aberta && "bg-muted",
      )}
    >
      <span className="grid h-11 w-11 shrink-0 place-items-center rounded-lg border bg-white p-1">
        <img src="/caco.webp" alt="Caco" className="max-h-full w-auto" />
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">
          {NOME_DO_AGENTE}
        </span>
        <span className="mt-0.5 block truncate text-xs text-muted-foreground">
          Pergunte sobre o escritório ou peça uma tarefa
        </span>
      </span>
      {p.naoLidas > 0 && (
        <span className="h-5 min-w-5 rounded-full bg-primary px-1.5 text-center text-[10px] font-bold text-primary-foreground tabular-nums">
          {p.naoLidas > 99 ? "99+" : p.naoLidas}
        </span>
      )}
    </button>
  );
}

// fixada no topo da lista do /chat; abrir começa limpo (Thiago, 16/12/2026): reaproveita uma conversa
// vazia com o agente ou cria outra (POST /v1/chat/agente/nova).
// As não lidas vêm da lista (a resposta do agente conta como não lida e o SSE relê a lista)
export function ItemDoAgente(p: {
  aberta: string | undefined;
  naoLidas: number;
  vazia: ConversaChat | undefined;
  aoAbrir: (c: ConversaChat) => void;
}) {
  const q = useConversaDoAgente();
  const nova = useNovaConversaDoAgente();
  if (q.isPending) return <Esqueleto className="mx-2 mt-2 h-14" />;
  if (q.isError) {
    return (
      <div
        role="alert"
        className="flex items-center justify-between gap-2 px-5 pt-3 text-xs"
      >
        <span className="text-destructive">
          Não foi possível abrir o {NOME_DO_AGENTE}.
        </span>
        <Button
          variante="contorno"
          className="h-7 text-xs"
          onClick={() => void q.refetch()}
        >
          Tentar de novo
        </Button>
      </div>
    );
  }
  const conversa = q.data;
  return (
    <div className="border-b p-2">
      {nova.isError && (
        <p role="alert" className="px-3 pb-1 text-xs text-destructive">
          Não foi possível abrir uma conversa nova. Tente de novo.
        </p>
      )}
      <Item
        naoLidas={p.naoLidas}
        aberta={conversa.id === p.aberta || p.vazia?.id === p.aberta}
        aoAbrir={() => {
          if (p.vazia) p.aoAbrir(p.vazia);
          else if (!nova.isPending)
            nova.mutate(undefined, { onSuccess: p.aoAbrir });
        }}
      />
    </div>
  );
}
