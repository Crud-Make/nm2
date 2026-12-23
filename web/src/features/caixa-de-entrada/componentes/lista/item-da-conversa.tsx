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

// linha densa de 40 px (spec 098, como a referência): avatar, nome, etiquetas e prévia, contador e horário à direita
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
          "flex h-10 w-full items-center gap-2 px-3 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset",
          aberta && "bg-muted hover:bg-muted",
        )}
      >
        <Avatar nome={nome} canal={conversa.canal} mini />
        <Nome conversa={conversa} nome={nome} />
        <span className="flex min-w-0 flex-1 items-center gap-1.5 overflow-hidden">
          {!modoPrecisa && <SeloDeAtendimento conversa={conversa} euId={euId} />}
          {conversa.parada && <SeloDeParada parada={conversa.parada} />}
          {conversa.agente && <SeloDoAgente agente={conversa.agente} />}
          {modoPrecisa ? (
            <MotivoDaEspera conversa={conversa} />
          ) : (
            <Previa texto={conversa.previa} forte={temNaoLidas} />
          )}
        </span>
        <span className="flex shrink-0 items-center gap-1.5 group-hover:invisible group-focus-within:invisible">
          <IconesDeMarca conversa={conversa} />
          {temNaoLidas && <ContadorDeNaoLidas total={conversa.naoLidas} />}
          {!temNaoLidas && conversa.naoLida && (
            // marcada à mão: ponto sem número, é decisão de alguém, não contagem
            <span
              className="size-2 shrink-0 rounded-full bg-primary"
              title="Marcada como não lida"
            />
          )}
          <Horario conversa={conversa} />
        </span>
      </button>
      <MenuDaConversa conversa={conversa} />
    </div>
  );
}

function Previa({ texto, forte }: { texto: string; forte: boolean }) {
  return (
    <span
      title={texto}
      className={cn("min-w-0 truncate text-[13px]", forte ? "text-texto-2" : "text-muted-foreground")}
    >
      {texto}
    </span>
  );
}

// nome em maiúsculas, cortado com "…" numa coluna fixa; o selo de cliente vai colado
function Nome({ conversa, nome }: { conversa: ConversaResumo; nome: string }) {
  const temNaoLidas = conversa.naoLidas > 0 || conversa.naoLida;
  return (
    <span className="flex w-[32%] max-w-56 min-w-0 shrink-0 items-center gap-1.5">
      <span
        title={nome}
        className={cn(
          "truncate text-[12.5px] tracking-wide uppercase",
          temNaoLidas ? "font-semibold" : "font-medium text-texto-2",
        )}
      >
        {nome}
      </span>
      {conversa.tipoContato === "cliente" && <SeloDeCliente />}
    </span>
  );
}

function Horario({ conversa }: { conversa: ConversaResumo }) {
  const temNaoLidas = conversa.naoLidas > 0 || conversa.naoLida;
  return (
    <time
      dateTime={conversa.ultimaMensagemEm}
      className={cn(
        "w-10 shrink-0 text-right text-[11px] tabular-nums",
        temNaoLidas ? "font-semibold text-primary" : "text-muted-foreground",
      )}
    >
      {horarioNaLista(conversa.ultimaMensagemEm)}
    </time>
  );
}

function ContadorDeNaoLidas({ total }: { total: number }) {
  return (
    <span className="grid h-4 min-w-4 shrink-0 place-items-center rounded-full bg-primary px-1 text-[10px] font-semibold text-primary-foreground tabular-nums">
      {total}
      <span className="sr-only"> não lidas</span>
    </span>
  );
}

// o tempo de espera é o que decide a ordem do dia: vem em destaque âmbar, com o motivo ao lado
function MotivoDaEspera({ conversa }: { conversa: ConversaResumo }) {
  const motivo = conversa.motivo ?? "Precisa de você";
  return (
    <span className="flex min-w-0 flex-1 items-center gap-1.5 text-xs">
      {conversa.aguardandoDesde !== undefined && (
        <time
          dateTime={conversa.aguardandoDesde}
          className="shrink-0 rounded bg-atencao-fundo px-1 leading-[18px] font-semibold text-atencao tabular-nums"
        >
          espera {tempoDeEspera(conversa.aguardandoDesde)}
        </time>
      )}
      <span title={motivo} className="max-w-[60%] shrink-0 truncate text-texto-2">
        {motivo}
      </span>
      <span title={conversa.previa} className="min-w-0 truncate text-muted-foreground">
        {conversa.previa}
      </span>
    </span>
  );
}
