import { cn } from "cn";

import type { Mensagem } from "@/api/tipos";

import { horarioDaMensagem } from "../../formatacao";
import type { MensagemNoHistorico } from "../../regras/agrupamento";
import { IconeStatus } from "../icones";
import { ConteudoDaMensagem } from "./conteudo-da-mensagem";

// raio 18px; do lado de quem mandou, o canto fica em 6px onde a bolha encosta na vizinha do grupo
function cantos(enviada: boolean, inicioDoGrupo: boolean): string {
  if (enviada)
    return cn(
      "rounded-[var(--canal-raio-bolha)] rounded-br-md",
      !inicioDoGrupo && "rounded-tr-md",
    );
  return cn(
    "rounded-[var(--canal-raio-bolha)] rounded-bl-md",
    !inicioDoGrupo && "rounded-tl-md",
  );
}

interface Props {
  linha: MensagemNoHistorico;
  // reenvio da mensagem que falhou; sem ele, o balão só mostra o motivo (nada de botão sem função)
  aoTentarDeNovo?: (mensagem: Mensagem) => void;
}

export function BalaoDeMensagem({ linha, aoTentarDeNovo }: Props) {
  const { mensagem, inicioDoGrupo } = linha;
  const { reacao } = mensagem;
  const enviada = mensagem.direcao === "enviada";
  return (
    <li
      className={cn(
        "flex",
        enviada ? "justify-end" : "justify-start",
        inicioDoGrupo ? "mt-3.5" : "mt-0.5",
        reacao !== undefined && "mb-3",
      )}
    >
      <div
        className={cn(
          "relative max-w-[min(68ch,75%)] px-3 py-2 text-sm leading-normal",
          cantos(enviada, inicioDoGrupo),
          enviada ? "bolha-enviada" : "shadow-bolha bolha-recebida",
        )}
      >
        {enviada && mensagem.autor === "humano" && inicioDoGrupo && (
          <p className="mb-0.5 text-[11px] font-semibold text-primary">
            {mensagem.autorNome ?? "Equipe"}
          </p>
        )}
        <ConteudoDaMensagem mensagem={mensagem} />
        <span className="-mb-0.5 flex items-center justify-end gap-1 text-[11px] text-muted-foreground tabular-nums">
          <time dateTime={mensagem.enviadaEm}>
            {horarioDaMensagem(mensagem.enviadaEm)}
          </time>
          {enviada && <IconeStatus status={mensagem.status} />}
        </span>
        {mensagem.status === "falhou" && (
          <NaoEnviada mensagem={mensagem} aoTentarDeNovo={aoTentarDeNovo} />
        )}
        {reacao !== undefined && <Reacao reacao={reacao} enviada={enviada} />}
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
        "absolute -bottom-3 rounded-full bg-card px-1.5 text-xs shadow-flutuante",
        enviada ? "right-2" : "left-2",
      )}
    >
      {reacao}
    </span>
  );
}

// não reenvia sozinho, para não mandar duas vezes ao cliente (spec 005, cenário 13)
function NaoEnviada({
  mensagem,
  aoTentarDeNovo,
}: Pick<Props, "aoTentarDeNovo"> & { mensagem: Mensagem }) {
  return (
    <div
      role="alert"
      className="mt-1 flex flex-wrap items-center justify-end gap-x-2 text-xs"
    >
      <span className="text-destructive">
        Não enviada{mensagem.erro === undefined ? "" : `: ${mensagem.erro}`}
      </span>
      {aoTentarDeNovo !== undefined && (
        <button
          type="button"
          onClick={() => aoTentarDeNovo(mensagem)}
          className="rounded font-semibold text-primary underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Tentar de novo
        </button>
      )}
    </div>
  );
}
