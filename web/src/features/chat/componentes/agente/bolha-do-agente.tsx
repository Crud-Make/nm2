import { cn } from "cn";

import { urlDoAnexo } from "../../api/anexos";
import { Miniatura } from "../miniatura";
import type { MensagemChat } from "../../api/mensagens";
import { horaDaMensagem } from "../../formatacao";
import { CartaoDaProposta } from "./cartao-da-proposta";
import { Markdown } from "./markdown";
import { AvaliarResposta } from "./avaliar-resposta";
import { BotaoOuvir } from "./ouvir-respostas";
import { DesfazerDaMensagem } from "./painel-do-caco";

export const NOME_DO_AGENTE = "Caco";

function Hora({ iso }: { iso: string }) {
  return (
    <p className="mt-1 text-[10px] text-muted-foreground tabular-nums">{horaDaMensagem(iso)}</p>
  );
}

// estilo de app de IA: o agente escreve em texto corrido, a pessoa em balão à direita; sem reações nem respostas
export function BolhaDoAgente(p: { m: MensagemChat; aoCorrigir: () => void }) {
  const { m } = p;
  const doAgente = m.doAgente === true;
  return (
    <li className={cn("flex flex-col", doAgente ? "items-start" : "items-end")}>
      <div
        className={cn(
          "text-[15px] leading-relaxed",
          doAgente ? "w-full" : "max-w-[85%] rounded-3xl bg-muted px-3.5 py-2",
        )}
      >
        {doAgente && <p className="sr-only">{NOME_DO_AGENTE}</p>}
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
        {m.tipo !== "audio" && (m.anexos ?? []).length > 0 && (
          <div className="mb-1 flex flex-wrap gap-2">
            {(m.anexos ?? []).map((a) => (
              <Miniatura
                key={a.id}
                url={urlDoAnexo(a.id)}
                nome={a.nomeArquivo}
                mime={a.mime}
                tamanho={a.tamanho}
              />
            ))}
          </div>
        )}
        {m.texto !== "" &&
          (doAgente ? (
            <Markdown texto={m.texto} />
          ) : (
            <p className="break-words whitespace-pre-wrap">{m.texto}</p>
          ))}
        {doAgente && m.propostaId !== undefined && (
          <CartaoDaProposta id={m.propostaId} conversaId={m.conversaId} aoCorrigir={p.aoCorrigir} />
        )}
        {doAgente && m.texto !== "" && (
          <div className="flex items-start gap-1">
            <BotaoOuvir id={m.id} />
            <AvaliarResposta id={m.id} />
          </div>
        )}
        {doAgente && m.cacoAcaoId !== undefined && <DesfazerDaMensagem id={m.cacoAcaoId} />}
        <Hora iso={m.criadaEm} />
      </div>
    </li>
  );
}

// bolha do Caco enquanto ele responde: "pensando…" animado e, se vier o parcial, o texto crescendo
export function Respondendo({ texto }: { texto?: string }) {
  return (
    <div role="status" aria-live="polite" className="mx-auto mt-6 max-w-3xl">
      <div className="w-full text-sm">
        {texto ? (
          <Markdown texto={texto} />
        ) : (
          <p className="animate-pulse text-muted-foreground">{NOME_DO_AGENTE} está pensando…</p>
        )}
      </div>
    </div>
  );
}
