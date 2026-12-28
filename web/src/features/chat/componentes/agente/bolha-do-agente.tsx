import { cn } from "cn";

import { urlDoAnexo } from "../../api/anexos";
import { Miniatura } from "../miniatura";
import type { MensagemChat } from "../../api/mensagens";
import { horaDaMensagem } from "../../formatacao";
import { CartaoDaProposta } from "./cartao-da-proposta";
import { RespostaDoCaco } from "./resposta-do-caco";
import { AvaliarResposta } from "./avaliar-resposta";
import { BotaoOuvir } from "./ouvir-respostas";
import { DesfazerDaMensagem } from "./painel-do-caco";
import { AvatarDoCaco } from "./marca-do-caco";

export const NOME_DO_AGENTE = "Caco";

function Hora({ iso, clara }: { iso: string; clara?: boolean }) {
  return (
    <p
      className={cn(
        "mt-1 text-[10px] tabular-nums",
        clara ? "text-right text-white/70" : "text-muted-foreground",
      )}
    >
      {horaDaMensagem(iso)}
    </p>
  );
}

function Anexos({ m }: { m: MensagemChat }) {
  if (m.tipo === "audio")
    return (m.anexos ?? []).map((a) => (
      <audio
        key={a.id}
        controls
        preload="none"
        src={urlDoAnexo(a.id)}
        aria-label="Mensagem de voz"
        className="max-w-full"
      />
    ));
  if ((m.anexos ?? []).length === 0) return null;
  return (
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
  );
}

// a pessoa em balão azul-marinho à direita; o Caco à esquerda, com a marca, o nome e um balão de
// verde bem claro com filete verde (cores da logo, caco.css); mensagens seguidas do mesmo autor
// não repetem a marca nem o nome
export function BolhaDoAgente(p: {
  m: MensagemChat;
  aoCorrigir: () => void;
  seguida?: boolean;
  className?: string;
}) {
  const { m } = p;
  if (m.doAgente !== true) {
    return (
      <li className={cn("flex justify-end", p.className)}>
        <div className="max-w-[min(85%,72ch)] rounded-2xl rounded-br-md bg-(--cc-azul) px-3.5 py-2 text-[15px] leading-relaxed text-(--cc-texto-usuario)">
          <Anexos m={m} />
          {m.texto !== "" && <p className="break-words whitespace-pre-wrap">{m.texto}</p>}
          <Hora iso={m.criadaEm} clara />
        </div>
      </li>
    );
  }
  return (
    <li className={cn("flex items-start gap-2.5", p.className)}>
      {p.seguida ? <span className="w-7 shrink-0" /> : <AvatarDoCaco />}
      <div className="flex max-w-[72ch] min-w-0 flex-col items-start">
        <p className={cn("mb-1 text-xs font-semibold text-(--cc-verde)", p.seguida && "sr-only")}>
          {NOME_DO_AGENTE}
        </p>
        <div className="max-w-full rounded-2xl rounded-tl-md border border-l-[3px] border-(--cc-verde-borda) border-l-(--cc-verde) bg-(--cc-verde-suave) px-3.5 py-2.5 text-[15px] leading-relaxed">
          <Anexos m={m} />
          {m.texto !== "" && <RespostaDoCaco texto={m.texto} />}
          {m.propostaId !== undefined && (
            <CartaoDaProposta
              id={m.propostaId}
              conversaId={m.conversaId}
              aoCorrigir={p.aoCorrigir}
            />
          )}
          {m.cacoAcaoId !== undefined && <DesfazerDaMensagem id={m.cacoAcaoId} />}
        </div>
        <div className="mt-0.5 flex items-start gap-1 pl-1">
          {m.texto !== "" && (
            <>
              <BotaoOuvir id={m.id} />
              <AvaliarResposta id={m.id} />
            </>
          )}
          <Hora iso={m.criadaEm} />
        </div>
      </div>
    </li>
  );
}

// bolha do Caco enquanto ele responde: "pensando…" animado e, se vier o parcial, o texto crescendo
export function Respondendo({ texto }: { texto?: string }) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="mx-auto mt-6 flex max-w-3xl items-start gap-2.5"
    >
      <AvatarDoCaco pensando />
      <div className="max-w-[72ch] min-w-0 flex-1 text-[15px] leading-relaxed">
        <p className="mb-1 text-xs font-semibold text-(--cc-verde)" aria-hidden>
          {NOME_DO_AGENTE}
        </p>
        {texto ? (
          <div className="rounded-2xl rounded-tl-md border border-l-[3px] border-(--cc-verde-borda) border-l-(--cc-verde) bg-(--cc-verde-suave) px-3.5 py-2.5">
            <RespostaDoCaco texto={texto} />
          </div>
        ) : (
          <p className="animate-pulse text-sm text-muted-foreground">
            {NOME_DO_AGENTE} está pensando…
          </p>
        )}
      </div>
    </div>
  );
}
