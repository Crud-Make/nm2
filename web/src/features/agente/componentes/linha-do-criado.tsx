import { useState } from "react";

import { Button } from "@/ui/button";

import type { Agente } from "../api/agentes";
import { useArquivarAgente, useDuplicarAgente } from "../api/cadastro";
import { formatarDataHora, mensagemDoErro } from "../formatacao";

interface Props {
  agente: Agente & { id: string };
  admin: boolean;
  aoAbrir: (id: string) => void;
}

// uma linha da lista de criados: nome, do que trata, se atende; abrir, duplicar e arquivar
export function LinhaDoCriado({ agente, admin, aoAbrir }: Props) {
  const [confirmando, setConfirmando] = useState(false);
  return (
    <li className="space-y-1.5 py-2.5">
      <div className="flex flex-wrap items-start gap-x-4 gap-y-2">
        <div className="min-w-0 flex-1 basis-64">
          <p className="font-medium">{agente.nome}</p>
          <p className="text-sm text-muted-foreground">{agente.assunto}</p>
        </div>
        <span className="text-sm text-muted-foreground">
          {agente.ligado ? "Ligado" : "Desligado"}
        </span>
        <div className="flex flex-wrap gap-1">
          <Button variante="contorno" className="h-8" onClick={() => aoAbrir(agente.id)}>
            Abrir {agente.nome}
          </Button>
          {admin && <Duplicar id={agente.id} nome={agente.nome ?? ""} />}
          {admin && !confirmando && (
            <Button variante="fantasma" className="h-8" onClick={() => setConfirmando(true)}>
              Arquivar
            </Button>
          )}
        </div>
      </div>
      {confirmando && <ConfirmarArquivar agente={agente} aoFechar={() => setConfirmando(false)} />}
    </li>
  );
}

function Duplicar({ id, nome }: { id: string; nome: string }) {
  const duplicar = useDuplicarAgente();
  return (
    <>
      <Button
        variante="fantasma"
        className="h-8"
        disabled={duplicar.isPending}
        onClick={() => duplicar.mutate(id)}
      >
        {duplicar.isPending ? "Duplicando…" : "Duplicar"}
      </Button>
      {duplicar.isError && (
        <p role="alert" className="basis-full text-xs text-destructive">
          {mensagemDoErro(duplicar.error, {
            padrao: `Não foi possível duplicar ${nome}. Tente de novo.`,
          })}
        </p>
      )}
    </>
  );
}

interface PropsDaConfirmacao {
  agente: Agente & { id: string };
  aoFechar: () => void;
}

// nada é apagado: o agente sai da escolha e as conversas dele voltam ao Atendimento automático (cenário 6)
function ConfirmarArquivar({ agente, aoFechar }: PropsDaConfirmacao) {
  const arquivar = useArquivarAgente();
  return (
    <div role="group" aria-label={`Confirmar arquivar ${agente.nome}`} className="space-y-2">
      <p className="text-sm">
        {agente.nome} deixa de receber mensagens a partir da próxima. As conversas que estão com ele
        voltam ao Atendimento automático. Instruções e histórico ficam guardados.
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          className="h-8"
          disabled={arquivar.isPending}
          onClick={() => arquivar.mutate(agente.id, { onSuccess: aoFechar })}
        >
          {arquivar.isPending ? "Arquivando…" : `Arquivar ${agente.nome}`}
        </Button>
        <Button variante="fantasma" className="h-8" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
      {arquivar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(arquivar.error, { padrao: "Não foi possível arquivar. Tente de novo." })}
        </p>
      )}
    </div>
  );
}

// arquivado não abre nem duplica: só fica registrado quando saiu
export function LinhaDoArquivado({ agente }: { agente: Agente }) {
  return (
    <li className="flex flex-wrap items-baseline gap-x-4 gap-y-1 py-2 text-sm">
      <span className="min-w-0 flex-1 text-muted-foreground">{agente.nome}</span>
      {agente.arquivadoEm !== undefined && (
        <span className="text-xs text-muted-foreground tabular-nums">
          Arquivado em {formatarDataHora(agente.arquivadoEm)}
        </span>
      )}
    </li>
  );
}
