import { cn } from "cn";

import { chaveDoAgente, useLigarAgente, type Agente } from "../api/agentes";
import { Chave } from "./chave";
import { ModoAssistido } from "./modo-assistido";
import { formatarDataHora, identificacao, mensagemDoErro } from "../formatacao";

interface Props {
  agente: Agente;
  admin: boolean;
  semLeitor: boolean;
}

export function LinhaDoPapel({ agente, admin, semLeitor }: Props) {
  const { nome, funcao } = identificacao(agente);
  const idDoNome = `papel-${chaveDoAgente(agente)}`;
  // desligar continua livre; ligar espera o Leitor
  const travado = semLeitor && !agente.ligado;
  return (
    <div className="flex flex-wrap items-start gap-x-6 gap-y-2">
      <div className="min-w-0 flex-1 basis-64">
        <p id={idDoNome} className="text-sm font-semibold">
          {nome}
        </p>
        <p className="text-xs text-muted-foreground">{funcao}</p>
        {travado && (
          <p className="mt-1 text-sm">
            Ligue antes o Leitor de movimentações: o aviso manda ao cliente o que ele leu.
          </p>
        )}
        <SituacaoDasVersoes agente={agente} />
      </div>
      <div className="flex flex-col items-end gap-1.5">
        {admin ? (
          <Interruptor agente={agente} idDoNome={idDoNome} travado={travado} />
        ) : (
          <Estado ligado={agente.ligado} />
        )}
        {agente.papel === "atendimento" && <ModoAssistido agente={agente} admin={admin} />}
      </div>
    </div>
  );
}

// qual versão atende agora e se há rascunho esperando publicação
function SituacaoDasVersoes({ agente }: { agente: Agente }) {
  const { publicada, rascunho } = agente;
  const quando = publicada.publicadaEm ?? publicada.criadaEm;
  return (
    <div className="mt-1 space-y-0.5 text-xs text-muted-foreground tabular-nums">
      <p>
        Atende agora com a versão {publicada.numero}, de {formatarDataHora(quando)}
        {publicada.publicadaPor !== undefined && ` por ${publicada.publicadaPor}`}
      </p>
      {rascunho !== undefined && (
        <p className="font-medium text-foreground">
          Rascunho da versão {rascunho.numero} ainda não publicado
        </p>
      )}
    </div>
  );
}

function Estado({ ligado }: { ligado: boolean }) {
  return (
    <span className={cn("text-sm", ligado ? "font-medium" : "text-muted-foreground")}>
      {ligado ? "Ligado" : "Desligado"}
    </span>
  );
}

interface PropsDoInterruptor {
  agente: Agente;
  idDoNome: string;
  travado: boolean;
}

function Interruptor({ agente, idDoNome, travado }: PropsDoInterruptor) {
  const ligar = useLigarAgente(chaveDoAgente(agente));
  // enquanto salva, mostra o estado pedido; se falhar, volta ao que o servidor tem
  const ligado = ligar.isPending ? ligar.variables : agente.ligado;
  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex items-center gap-3">
        <span className="text-sm tabular-nums" aria-live="polite">
          {ligar.isPending ? "Salvando…" : ligado ? "Ligado" : "Desligado"}
        </span>
        <Chave
          ligado={ligado}
          idDoNome={idDoNome}
          bloqueado={ligar.isPending || travado}
          aoTrocar={() => ligar.mutate(!agente.ligado)}
        />
      </div>
      {ligar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(ligar.error, { padrao: "Não foi possível salvar. Tente de novo." })}
        </p>
      )}
    </div>
  );
}
