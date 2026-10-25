import { cn } from "cn";

import { ehStatus, ErroDaApi } from "@/api/erro";

import { useLigarAgente, type Agente } from "../api/agentes";
import { formatarDataHora, PAPEIS } from "../formatacao";

export function LinhaDoPapel({ agente, admin }: { agente: Agente; admin: boolean }) {
  const { nome, funcao } = PAPEIS[agente.papel];
  const idDoNome = `papel-${agente.papel}`;
  return (
    <div className="flex flex-wrap items-start gap-x-6 gap-y-2">
      <div className="min-w-0 flex-1 basis-64">
        <p id={idDoNome} className="font-medium">
          {nome}
        </p>
        <p className="text-sm text-muted-foreground">{funcao}</p>
        <SituacaoDasVersoes agente={agente} />
      </div>
      {admin ? (
        <Interruptor agente={agente} idDoNome={idDoNome} />
      ) : (
        <Estado ligado={agente.ligado} />
      )}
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

function Interruptor({ agente, idDoNome }: { agente: Agente; idDoNome: string }) {
  const ligar = useLigarAgente(agente.papel);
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
          salvando={ligar.isPending}
          aoTrocar={() => ligar.mutate(!agente.ligado)}
        />
      </div>
      {ligar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(ligar.error)}
        </p>
      )}
    </div>
  );
}

// 409: o servidor diz o que falta para ligar (ex.: a chave do provedor)
function mensagemDoErro(erro: Error): string {
  if (ehStatus(erro, 403)) return "Só um admin liga ou desliga.";
  if (erro instanceof ErroDaApi && erro.status === 409 && erro.titulo !== undefined) {
    return erro.titulo;
  }
  return "Não foi possível salvar. Tente de novo.";
}

interface PropsDaChave {
  ligado: boolean;
  idDoNome: string;
  salvando: boolean;
  aoTrocar: () => void;
}

function Chave({ ligado, idDoNome, salvando, aoTrocar }: PropsDaChave) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={ligado}
      aria-labelledby={idDoNome}
      disabled={salvando}
      onClick={aoTrocar}
      className={cn(
        "relative h-6 w-11 shrink-0 rounded-full transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-60",
        ligado ? "bg-canal-acento" : "bg-muted-foreground/40",
      )}
    >
      <span
        aria-hidden
        className={cn(
          "absolute top-0.5 left-0.5 size-5 rounded-full bg-card transition-transform", // unslop-ignore: botão do interruptor é redondo por natureza
          ligado && "translate-x-5",
        )}
      />
    </button>
  );
}
