import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import { useCriarSubtarefa } from "../../api/ficha";
import type { TarefaCompleta, TarefaNaLista } from "../../api/tipos";
import { formatarData } from "../../datas";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

interface Props {
  tarefa: TarefaCompleta;
  aoAbrirTarefa: (id: string) => void;
}

// abrir a subtarefa troca o painel; ela mostra as suas próprias, e assim por diante (até 7 níveis)
export function SubtarefasDaTarefa({ tarefa, aoAbrirTarefa }: Props) {
  const subtarefas = tarefa.subtarefasDiretas;
  return (
    <section aria-label="Subtarefas" className="flex flex-col gap-2">
      <h3 className="text-xs font-semibold text-texto-2">
        Subtarefas <span className="font-normal tabular-nums">{subtarefas.length}</span>
      </h3>
      {subtarefas.length === 0 ? (
        <p className="text-[13px] text-muted-foreground">Nenhuma subtarefa.</p>
      ) : (
        <ul className="rounded-lg border">
          {subtarefas.map((s) => (
            <LinhaDaSubtarefa key={s.id} subtarefa={s} aoAbrir={() => aoAbrirTarefa(s.id)} />
          ))}
        </ul>
      )}
      <NovaSubtarefa paiId={tarefa.id} />
    </section>
  );
}

function LinhaDaSubtarefa({
  subtarefa,
  aoAbrir,
}: {
  subtarefa: TarefaNaLista;
  aoAbrir: () => void;
}) {
  return (
    <li className="flex h-9 items-center gap-3 border-b px-3 text-[13px] last:border-b-0">
      <button
        type="button"
        onClick={aoAbrir}
        className="min-w-0 flex-1 truncate text-left hover:underline"
      >
        {subtarefa.descricao}
      </button>
      <span className="w-28 truncate text-texto-2">
        {subtarefa.responsavel?.nome ?? "Sem responsável"}
      </span>
      <span className="w-20 text-right text-texto-2 tabular-nums">
        {formatarData(subtarefa.prazo, false)}
      </span>
    </li>
  );
}

function NovaSubtarefa({ paiId }: { paiId: string }) {
  const [nome, setNome] = useState("");
  const criar = useCriarSubtarefa(paiId);
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const descricao = nome.trim();
    if (descricao === "") return;
    criar.mutate({ descricao }, { onSuccess: () => setNome("") });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-1">
      <div className="flex gap-2">
        <input
          aria-label="Nome da subtarefa"
          value={nome}
          maxLength={500}
          placeholder="Nome da subtarefa"
          onChange={(e) => setNome(e.target.value)}
          className="h-8 min-w-0 flex-1 rounded-md border border-input bg-card px-2 text-[13px]"
        />
        <Button type="submit" variante="contorno" className="h-8" disabled={criar.isPending}>
          Criar subtarefa
        </Button>
      </div>
      <ErroPerto texto={mensagemDoErro(criar.error)} />
    </form>
  );
}
