import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { horarioNaLista, nomeDoContato, tempoDeEspera } from "../../formatacao";
import { Avatar } from "../avatar";
import { SeloDeAtendimento } from "../selo-de-atendimento";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  aberta: boolean;
  modoPrecisa: boolean;
  aoAbrir: () => void;
}

export function ItemDaConversa({ conversa, euId, aberta, modoPrecisa, aoAbrir }: Props) {
  const nome = nomeDoContato(conversa);
  const temNaoLidas = conversa.naoLidas > 0;
  return (
    <button
      type="button"
      onClick={aoAbrir}
      aria-current={aberta ? "true" : undefined}
      data-canal={conversa.canal}
      className={cn(
        "relative flex w-full gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/70 focus-visible:bg-muted focus-visible:outline-none",
        aberta &&
          "bg-muted before:absolute before:inset-y-2 before:left-0 before:w-1 before:rounded-r-full before:fundo-acento-do-canal",
      )}
    >
      <Avatar nome={nome} canal={conversa.canal} />
      <div className="min-w-0 flex-1 space-y-0.5">
        <LinhaDoNome conversa={conversa} euId={euId} nome={nome} mostrarSelo={!modoPrecisa} />
        <div className="flex items-center gap-2">
          <p
            className={cn(
              "truncate text-sm",
              temNaoLidas ? "text-foreground" : "text-muted-foreground",
            )}
          >
            {conversa.previa}
          </p>
          {temNaoLidas && <ContadorDeNaoLidas total={conversa.naoLidas} />}
        </div>
        {modoPrecisa && <MotivoDaEspera conversa={conversa} />}
      </div>
    </button>
  );
}

function ContadorDeNaoLidas({ total }: { total: number }) {
  return (
    <span className="ml-auto grid h-5 min-w-5 shrink-0 place-items-center rounded-full bg-destaque px-1.5 text-[11px] font-semibold text-destaque-foreground tabular-nums">
      {total}
      <span className="sr-only"> não lidas</span>
    </span>
  );
}

function MotivoDaEspera({ conversa }: { conversa: ConversaResumo }) {
  return (
    <p className="flex items-center gap-1.5 pt-0.5 text-xs text-atencao">
      <span className="truncate font-medium">{conversa.motivo ?? "A IA pediu ajuda"}</span>
      {conversa.aguardandoDesde !== undefined && (
        <time dateTime={conversa.aguardandoDesde} className="shrink-0 opacity-80">
          · espera {tempoDeEspera(conversa.aguardandoDesde)}
        </time>
      )}
    </p>
  );
}

interface LinhaProps {
  conversa: ConversaResumo;
  euId: string;
  nome: string;
  mostrarSelo: boolean;
}

function LinhaDoNome({ conversa, euId, nome, mostrarSelo }: LinhaProps) {
  const temNaoLidas = conversa.naoLidas > 0;
  return (
    <div className="flex items-center gap-2">
      <p className={cn("truncate text-sm", temNaoLidas ? "font-semibold" : "font-medium")}>
        {nome}
      </p>
      {mostrarSelo && <SeloDeAtendimento conversa={conversa} euId={euId} />}
      <time
        dateTime={conversa.ultimaMensagemEm}
        className={cn(
          "ml-auto shrink-0 text-xs tabular-nums",
          temNaoLidas ? "font-medium text-destaque" : "text-muted-foreground",
        )}
      >
        {horarioNaLista(conversa.ultimaMensagemEm)}
      </time>
    </div>
  );
}
