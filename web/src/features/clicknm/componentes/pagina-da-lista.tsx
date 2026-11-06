import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMudarStatusDaTarefa, useTarefasDaLista, type PaginaDaLista } from "../api/tarefas";
import type { Lista, Status } from "../api/tipos";
import { agruparTarefas, type GrupoDaLista } from "../regras";
import { LinhaDaTarefa } from "./linha-da-tarefa";

interface Props {
  lista: Lista;
  podeConfigurar: boolean;
  aoAbrirTarefa: (id: string) => void;
  aoEditarStatus: () => void;
}

export function PaginaDaLista(p: Props) {
  const [incluirFechadas, setIncluirFechadas] = useState(false);
  const [pagina, setPagina] = useState(1);
  const consulta = useTarefasDaLista(p.lista.id, { incluirFechadas, pagina });
  return (
    <section aria-label={p.lista.nome} className="flex flex-col gap-4">
      <header className="flex items-center gap-3">
        <h1 className="flex-1 text-[15px] font-semibold">{p.lista.nome}</h1>
        <label className="flex items-center gap-2 text-[13px] text-texto-2">
          <input
            type="checkbox"
            checked={incluirFechadas}
            onChange={(e) => {
              setIncluirFechadas(e.target.checked);
              setPagina(1);
            }}
          />
          Incluir fechadas
        </label>
        {p.podeConfigurar && (
          <Button variante="contorno" className="h-8" onClick={p.aoEditarStatus}>
            Editar status da lista
          </Button>
        )}
      </header>
      <Conteudo {...p} consulta={consulta} pagina={pagina} aoPaginar={setPagina} />
    </section>
  );
}

type Consulta = ReturnType<typeof useTarefasDaLista>;

function Conteudo(
  p: Props & { consulta: Consulta; pagina: number; aoPaginar: (n: number) => void },
) {
  const { consulta } = p;
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando tarefas">
        <div className="flex flex-col gap-2">
          {[1, 2, 3, 4].map((i) => (
            <Esqueleto key={i} className="h-10" />
          ))}
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as tarefas desta lista."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.tarefas.length === 0 && p.pagina === 1) {
    return <EstadoVazio titulo="Nenhuma tarefa nesta lista" />;
  }
  return (
    <>
      <Grupos listaId={p.lista.id} dados={consulta.data} aoAbrirTarefa={p.aoAbrirTarefa} />
      <Paginacao pagina={p.pagina} temMais={consulta.data.temMais} aoPaginar={p.aoPaginar} />
    </>
  );
}

function Grupos({
  listaId,
  dados,
  aoAbrirTarefa,
}: {
  listaId: string;
  dados: PaginaDaLista;
  aoAbrirTarefa: (id: string) => void;
}) {
  const mudar = useMudarStatusDaTarefa(listaId);
  const status = dados.status.itens;
  return (
    <div className="flex flex-col gap-4">
      {mudar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível mudar o status; a tarefa voltou para onde estava.
        </p>
      )}
      {agruparTarefas(status, dados.tarefas).map((grupo) => (
        <BlocoDoStatus
          key={grupo.status.id}
          grupo={grupo}
          status={status}
          aoAbrirTarefa={aoAbrirTarefa}
          aoMudar={(tarefaId, statusId) => mudar.mutate({ tarefaId, statusId })}
        />
      ))}
    </div>
  );
}

interface BlocoProps {
  grupo: GrupoDaLista;
  status: Status[];
  aoAbrirTarefa: (id: string) => void;
  aoMudar: (tarefaId: string, statusId: string) => void;
}

function BlocoDoStatus({ grupo, status, aoAbrirTarefa, aoMudar }: BlocoProps) {
  const { status: s, tarefas } = grupo;
  return (
    <section aria-label={s.nome}>
      <h2 className="mb-1 flex items-center gap-2 text-xs font-semibold text-texto-2">
        <span aria-hidden className="size-2 rounded-full" style={{ backgroundColor: s.cor }} />
        {s.nome}
        <span className="font-normal tabular-nums">{tarefas.length}</span>
      </h2>
      <ul className="rounded-lg border bg-card">
        {tarefas.map((t) => (
          <LinhaDaTarefa
            key={t.id}
            tarefa={t}
            status={status}
            aoAbrir={() => aoAbrirTarefa(t.id)}
            aoMudarStatus={(statusId) => aoMudar(t.id, statusId)}
          />
        ))}
      </ul>
    </section>
  );
}

function Paginacao({
  pagina,
  temMais,
  aoPaginar,
}: {
  pagina: number;
  temMais: boolean;
  aoPaginar: (n: number) => void;
}) {
  if (pagina === 1 && !temMais) return null;
  return (
    <nav aria-label="Páginas" className="flex items-center justify-end gap-2 text-[13px]">
      <Button
        variante="contorno"
        className="h-8"
        disabled={pagina === 1}
        onClick={() => aoPaginar(pagina - 1)}
      >
        Página anterior
      </Button>
      <span className="text-texto-2 tabular-nums">Página {pagina}</span>
      <Button
        variante="contorno"
        className="h-8"
        disabled={!temMais}
        onClick={() => aoPaginar(pagina + 1)}
      >
        Próxima página
      </Button>
    </nav>
  );
}
