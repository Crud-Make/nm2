import { cn } from "cn";

import type { Mensagem } from "@/api/tipos";

import { horarioDaMensagem } from "../../formatacao";
import { conteudoDaMensagem } from "../../regras/conteudo";
import { IconeStatus } from "../icones";

function Conteudo({ mensagem }: { mensagem: Mensagem }) {
  const conteudo = conteudoDaMensagem(mensagem);
  if (conteudo.tipo === "apagada") {
    return <p className="text-muted-foreground italic">Mensagem apagada pelo cliente</p>;
  }
  if (conteudo.tipo === "texto") {
    return <p className="break-words whitespace-pre-wrap">{conteudo.texto}</p>;
  }
  return (
    <p className="break-words whitespace-pre-wrap">
      <span className="text-muted-foreground">[{conteudo.rotulo}]</span>
      {conteudo.legenda !== undefined && ` ${conteudo.legenda}`}
    </p>
  );
}

function Autor({ mensagem }: { mensagem: Mensagem }) {
  if (mensagem.autor === "ia") {
    return (
      <span className="rounded bg-foreground/8 px-1 text-[10px] font-semibold tracking-wide text-muted-foreground">
        IA
      </span>
    );
  }
  if (mensagem.autor === "humano") {
    return (
      <span className="text-[11px] font-medium text-primary">{mensagem.autorNome ?? "Equipe"}</span>
    );
  }
  return null;
}

export function BalaoDeMensagem({ mensagem }: { mensagem: Mensagem }) {
  const enviada = mensagem.direcao === "enviada";
  return (
    <li
      className={cn(
        "flex",
        enviada ? "justify-end" : "justify-start",
        mensagem.reacao !== undefined && "mb-3",
      )}
    >
      <div
        className={cn(
          "relative max-w-[min(32rem,85%)] rounded-xl px-3 pt-1.5 pb-1 text-sm shadow-xs",
          enviada ? "rounded-tr-sm bg-balao-saida" : "rounded-tl-sm bg-balao-entrada",
        )}
      >
        {enviada && (
          <div className="mb-0.5">
            <Autor mensagem={mensagem} />
          </div>
        )}
        <Conteudo mensagem={mensagem} />
        <span className="mt-0.5 flex items-center justify-end gap-1 text-[11px] text-muted-foreground tabular-nums">
          <time dateTime={mensagem.enviadaEm}>{horarioDaMensagem(mensagem.enviadaEm)}</time>
          {enviada && <IconeStatus status={mensagem.status} />}
        </span>
        {mensagem.reacao !== undefined && <Reacao reacao={mensagem.reacao} enviada={enviada} />}
      </div>
    </li>
  );
}

// a reação do cliente aparece sobre a mensagem de destino (spec 003, cenário 11)
function Reacao({ reacao, enviada }: { reacao: string; enviada: boolean }) {
  return (
    <span
      aria-label={`Reação ${reacao}`}
      className={cn(
        "absolute -bottom-3 rounded-full bg-card px-1.5 text-xs shadow-sm ring-1 ring-border",
        enviada ? "right-2" : "left-2",
      )}
    >
      {reacao}
    </span>
  );
}
