import { cn } from "cn";

import type { Mensagem } from "@/api/tipos";

import { horarioDaMensagem } from "../../formatacao";
import type { MensagemNoHistorico } from "../../regras/agrupamento";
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

// raio 18px; do lado de quem mandou, o canto fica em 6px onde a bolha encosta na vizinha do grupo
function cantos(enviada: boolean, inicioDoGrupo: boolean): string {
  if (enviada)
    return cn("rounded-[var(--canal-raio-bolha)] rounded-br-md", !inicioDoGrupo && "rounded-tr-md");
  return cn("rounded-[var(--canal-raio-bolha)] rounded-bl-md", !inicioDoGrupo && "rounded-tl-md");
}

export function BalaoDeMensagem({ linha }: { linha: MensagemNoHistorico }) {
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
        <Conteudo mensagem={mensagem} />
        <span className="-mb-0.5 flex items-center justify-end gap-1 text-[11px] text-muted-foreground tabular-nums">
          <time dateTime={mensagem.enviadaEm}>{horarioDaMensagem(mensagem.enviadaEm)}</time>
          {enviada && <IconeStatus status={mensagem.status} />}
        </span>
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
