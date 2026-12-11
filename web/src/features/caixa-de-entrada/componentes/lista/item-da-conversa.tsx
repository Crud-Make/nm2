import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { horarioNaLista, nomeDoContato, tempoDeEspera } from "../../formatacao";
import { Avatar } from "../avatar";
import { SeloDeAtendimento } from "../selo-de-atendimento";
import { SeloDoAgente } from "../selo-do-agente";
import { IconesDeMarca } from "./icones-de-marca";
import { MenuDaConversa } from "./menu-da-conversa";
import { SeloDeCliente, SeloDeParada } from "./selo-de-parada";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  aberta: boolean;
  modoPrecisa: boolean;
  aoAbrir: () => void;
}

export function ItemDaConversa({
  conversa,
  euId,
  aberta,
  modoPrecisa,
  aoAbrir,
}: Props) {
  const nome = nomeDoContato(conversa);
  const temNaoLidas = conversa.naoLidas > 0;
  return (
    <div className="group relative">
      <button
        type="button"
        onClick={aoAbrir}
        aria-current={aberta ? "true" : undefined}
        className={cn(
          "flex w-full gap-3 rounded-lg px-3 py-2.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset",
          aberta && "bg-muted hover:bg-muted",
        )}
      >
        <Avatar nome={nome} canal={conversa.canal} />
        <div className="min-w-0 flex-1">
          <LinhaDoNome
            conversa={conversa}
            euId={euId}
            nome={nome}
            mostrarSelo={!modoPrecisa}
          />
          <div className="mt-0.5 flex items-center gap-2">
            <p
              className={cn(
                "truncate text-[13px]",
                temNaoLidas ? "text-texto-2" : "text-muted-foreground",
              )}
            >
              {conversa.previa}
            </p>
            <IconesDeMarca conversa={conversa} />
            {temNaoLidas && <ContadorDeNaoLidas total={conversa.naoLidas} />}
            {!temNaoLidas && conversa.naoLida && (
              // marcada à mão: ponto sem número, é decisão de alguém, não contagem
              <span
                className="ml-auto size-2 shrink-0 rounded-full bg-primary"
                title="Marcada como não lida"
              />
            )}
          </div>
          {modoPrecisa && <MotivoDaEspera conversa={conversa} />}
          {(conversa.parada !== undefined || conversa.agente !== undefined) && (
            <p className="mt-1.5 flex flex-wrap items-center gap-1.5 text-xs">
              {conversa.parada && <SeloDeParada parada={conversa.parada} />}
              {conversa.agente && <SeloDoAgente agente={conversa.agente} />}
            </p>
          )}
        </div>
      </button>
      <MenuDaConversa conversa={conversa} />
    </div>
  );
}

function ContadorDeNaoLidas({ total }: { total: number }) {
  return (
    <span className="ml-auto grid h-5 min-w-5 shrink-0 place-items-center rounded-full bg-primary px-1.5 text-[11px] font-semibold text-primary-foreground tabular-nums">
      {total}
      <span className="sr-only"> não lidas</span>
    </span>
  );
}

// o tempo de espera é o que decide a ordem do dia: vem em destaque âmbar
function MotivoDaEspera({ conversa }: { conversa: ConversaResumo }) {
  return (
    <p className="mt-1.5 flex items-center gap-2 text-xs">
      {conversa.aguardandoDesde !== undefined && (
        <time
          dateTime={conversa.aguardandoDesde}
          className="shrink-0 rounded-md bg-atencao-fundo px-1.5 py-0.5 font-semibold text-atencao tabular-nums"
        >
          espera {tempoDeEspera(conversa.aguardandoDesde)}
        </time>
      )}
      <span className="truncate text-texto-2">
        {conversa.motivo ?? "Precisa de você"}
      </span>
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
  const temNaoLidas = conversa.naoLidas > 0 || conversa.naoLida;
  return (
    <div className="flex items-center gap-2">
      <p
        className={cn(
          "truncate text-sm",
          temNaoLidas ? "font-semibold" : "font-medium",
        )}
      >
        {nome}
      </p>
      {conversa.tipoContato === "cliente" && <SeloDeCliente />}
      {mostrarSelo && <SeloDeAtendimento conversa={conversa} euId={euId} />}
      <time
        dateTime={conversa.ultimaMensagemEm}
        className={cn(
          "ml-auto shrink-0 text-[11px] tabular-nums",
          temNaoLidas ? "font-semibold text-primary" : "text-muted-foreground",
        )}
      >
        {horarioNaLista(conversa.ultimaMensagemEm)}
      </time>
    </div>
  );
}
