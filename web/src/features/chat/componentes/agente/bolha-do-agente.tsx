import { cn } from "cn";

import { urlDoAnexo } from "../../api/anexos";
import type { MensagemChat } from "../../api/mensagens";
import { horaDaMensagem } from "../../formatacao";
import { CartaoDaProposta } from "./cartao-da-proposta";

export const NOME_DO_AGENTE = "Agente da equipe";

function Hora({ iso }: { iso: string }) {
  return (
    <p className="mt-0.5 text-right text-[10px] tabular-nums opacity-70">{horaDaMensagem(iso)}</p>
  );
}

// na conversa do agente só há a pessoa (direita) e o agente (esquerda): sem reações nem respostas
export function BolhaDoAgente(p: { m: MensagemChat; aoCorrigir: () => void }) {
  const { m } = p;
  const doAgente = m.doAgente === true;
  return (
    <li className={cn("flex flex-col", doAgente ? "items-start" : "items-end")}>
      <div
        className={cn(
          "max-w-[75%] rounded-lg px-3 py-2 text-sm",
          doAgente ? "bg-muted" : "bg-primary text-primary-foreground",
        )}
      >
        {doAgente && <p className="text-xs font-medium">{NOME_DO_AGENTE}</p>}
        {m.tipo === "audio" &&
          (m.anexos ?? []).map((a) => (
            <audio
              key={a.id}
              controls
              preload="none"
              src={urlDoAnexo(a.id)}
              aria-label="Mensagem de voz"
              className="max-w-full"
            />
          ))}
        {m.texto !== "" && <p className="break-words whitespace-pre-wrap">{m.texto}</p>}
        {doAgente && m.propostaId !== undefined && (
          <CartaoDaProposta id={m.propostaId} conversaId={m.conversaId} aoCorrigir={p.aoCorrigir} />
        )}
        <Hora iso={m.criadaEm} />
      </div>
    </li>
  );
}

export function Respondendo() {
  return (
    <p role="status" className="px-1 py-2 text-xs text-muted-foreground">
      {NOME_DO_AGENTE} está respondendo…
    </p>
  );
}
