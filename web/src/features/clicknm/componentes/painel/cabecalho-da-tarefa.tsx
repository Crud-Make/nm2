import { useState } from "react";

import { useEditarTarefa, usePorNoStatus } from "../../api/ficha";
import { useStatusDoNo } from "../../api/status";
import type { TarefaCompleta } from "../../api/tipos";
import { ordenarStatus } from "../../regras";
import { TEXTO_DO_AVISO } from "../../rotulos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { LinkDoClickUp } from "../importar/link-do-clickup";

interface Props {
  tarefa: TarefaCompleta;
  aoAbrirTarefa: (id: string) => void;
  aoFechar: () => void;
}

export function CabecalhoDaTarefa({ tarefa, aoAbrirTarefa, aoFechar }: Props) {
  return (
    <header className="flex flex-col gap-2 border-b p-4">
      <div className="flex items-center gap-2 text-xs text-muted-foreground">
        {tarefa.tarefaPaiId !== undefined && (
          <button
            type="button"
            className="hover:text-foreground hover:underline"
            onClick={() => aoAbrirTarefa(tarefa.tarefaPaiId ?? "")}
          >
            Abrir tarefa de cima
          </button>
        )}
        <span className="flex-1" />
        {tarefa.linkClickUp !== undefined && <LinkDoClickUp url={tarefa.linkClickUp} />}
        <button type="button" className="hover:text-foreground" onClick={aoFechar}>
          Fechar painel
        </button>
      </div>
      <Nome key={tarefa.descricao} tarefa={tarefa} />
      <StatusDaTarefa tarefa={tarefa} />
      <Contagens tarefa={tarefa} />
    </header>
  );
}

function Nome({ tarefa }: { tarefa: TarefaCompleta }) {
  const [nome, setNome] = useState(tarefa.descricao);
  const editar = useEditarTarefa(tarefa.id);
  const gravar = () => {
    const limpo = nome.trim();
    if (limpo === tarefa.descricao) return;
    if (limpo === "") return setNome(tarefa.descricao);
    editar.mutate({ descricao: limpo });
  };
  return (
    <>
      <input
        aria-label="Nome da tarefa"
        value={nome}
        maxLength={500}
        onChange={(e) => setNome(e.target.value)}
        onBlur={gravar}
        onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
        className="rounded-md px-1 text-[15px] font-semibold hover:bg-pairar focus-visible:bg-card focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
      />
      <ErroPerto texto={mensagemDoErro(editar.error)} />
    </>
  );
}

function StatusDaTarefa({ tarefa }: { tarefa: TarefaCompleta }) {
  const status = useStatusDoNo("lista", tarefa.listaId);
  const mudar = usePorNoStatus(tarefa.id);
  const avisos = mudar.data?.avisos ?? [];
  if (tarefa.statusId === undefined || status.data === undefined) {
    return status.isError ? <ErroPerto texto="Não foi possível carregar os status." /> : null;
  }
  return (
    <div className="flex flex-col gap-1">
      <select
        aria-label="Status"
        value={tarefa.statusId}
        onChange={(e) => mudar.mutate(e.target.value)}
        className="h-8 w-48 rounded-md border border-input bg-card px-2 text-[13px]"
      >
        {ordenarStatus(status.data.itens).map((s) => (
          <option key={s.id} value={s.id}>
            {s.nome}
          </option>
        ))}
      </select>
      {avisos.map((a) => (
        <p key={a} role="status" className="text-xs text-atencao">
          {TEXTO_DO_AVISO[a]}
        </p>
      ))}
      <ErroPerto texto={mudar.isError ? "Não foi possível mudar o status." : undefined} />
    </div>
  );
}

function Contagens({ tarefa }: { tarefa: TarefaCompleta }) {
  const partes = [
    tarefa.subtarefas && tarefa.subtarefas.total > 0
      ? `${tarefa.subtarefas.fechadas}/${tarefa.subtarefas.total} subtarefas fechadas`
      : undefined,
    tarefa.checklist && tarefa.checklist.total > 0
      ? `${tarefa.checklist.feitos}/${tarefa.checklist.total} itens feitos`
      : undefined,
  ].filter((x) => x !== undefined);
  if (partes.length === 0) return null;
  return <p className="text-xs text-muted-foreground tabular-nums">{partes.join(" · ")}</p>;
}
