import { cn } from "cn";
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
    <li className="flex items-start gap-3 py-1.5">
      <button
        type="button"
        role="checkbox"
        aria-checked={concluido}
        aria-label={concluido ? "Marcar como pendente" : "Marcar como feito"}
        disabled={mudar.isPending}
        onClick={() =>
          mudar.mutate({ id: lembrete.id, status: concluido ? "pendente" : "concluido" })
        }
        className={cn(
          "mt-0.5 grid size-5 shrink-0 place-items-center rounded-full border-2",
          concluido
            ? "border-emerald-600 bg-emerald-600 text-white"
            : "border-muted-foreground/40 hover:border-primary",
        )}
      >
        {concluido && (
          <svg
            viewBox="0 0 24 24"
            className="size-3"
            fill="none"
            stroke="currentColor"
            strokeWidth="3"
            aria-hidden
          >
            <path d="M20 6 9 17l-5-5" />
          </svg>
        )}
      </button>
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
    </li>
  );
}

// spec 072, cenário 5: até 4, os pendentes primeiro
function primeiros(lista: readonly Lembrete[]): Lembrete[] {
  const pendentes = lista.filter((l) => l.status !== "concluido");
  const feitos = lista.filter((l) => l.status === "concluido");
  return [...pendentes, ...feitos].slice(0, 4);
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
      {primeiros(consulta.data).map((l) => (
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
          <Button
            variante="contorno"
            className="size-8 p-0"
            aria-label="Novo lembrete"
            onClick={() => setAberto(true)}
          >
            +
          </Button>
        ) : undefined
      }
    >
      <Lista />
      {aberto && <NovoLembreteDialog aoFechar={() => setAberto(false)} />}
    </Bloco>
  );
}
