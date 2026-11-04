import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useLembretes, useMudarStatusDoLembrete, type Lembrete } from "../api/lembretes";
import { NovoLembreteDialog } from "./novo-lembrete";
import { Bloco } from "./pecas";

function Linha({ lembrete }: { lembrete: Lembrete }) {
  const mudar = useMudarStatusDoLembrete();
  const concluido = lembrete.status === "concluido";
  return (
    <li className="flex items-start gap-3 py-2.5">
      <div className="min-w-0 flex-1">
        <p className={concluido ? "text-sm text-muted-foreground line-through" : "text-sm"}>
          {lembrete.mensagem}
        </p>
        {lembrete.criadoPor !== undefined && (
          <p className="mt-0.5 text-[11px] text-muted-foreground">de {lembrete.criadoPor}</p>
        )}
        {mudar.isError && (
          <p role="alert" className="mt-1 text-xs text-destructive">
            Não deu para salvar. Tente de novo.
          </p>
        )}
      </div>
      <Button
        variante="contorno"
        className="h-8 shrink-0 px-3 text-xs"
        disabled={mudar.isPending}
        onClick={() =>
          mudar.mutate({ id: lembrete.id, status: concluido ? "pendente" : "concluido" })
        }
      >
        {concluido ? "Reabrir" : "Concluir"}
      </Button>
    </li>
  );
}

function Lista() {
  const consulta = useLembretes();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando lembretes">
        <Esqueleto className="h-16" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar os lembretes."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhum lembrete para você.</p>;
  }
  return (
    <ul className="divide-y">
      {consulta.data.map((l) => (
        <Linha key={l.id} lembrete={l} />
      ))}
    </ul>
  );
}

export function LembretesCard({ admin }: { admin: boolean }) {
  const [aberto, setAberto] = useState(false);
  return (
    <Bloco
      icone="recibo"
      titulo="Meus lembretes"
      subtitulo="Recados que o admin deixou para você"
      acao={
        admin ? (
          <Button variante="contorno" className="h-8 px-3 text-xs" onClick={() => setAberto(true)}>
            Novo lembrete
          </Button>
        ) : undefined
      }
    >
      <Lista />
      {aberto && <NovoLembreteDialog aoFechar={() => setAberto(false)} />}
    </Bloco>
  );
}
