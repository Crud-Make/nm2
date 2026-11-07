import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useMaisDoGrupo,
  type ConfigVisualizacao,
  type DonoVisualizacao,
  type GrupoConsulta,
} from "../../api/visualizacoes";
import type { Status, TarefaNaLista } from "../../api/tipos";
import { ErroPerto } from "../erro-perto";
import { arrumarSubtarefas, rotuloDoGrupo, type ColunaPosta } from "./arrumar";
import type { Nomes } from "./celula";
import { LinhaDaLista } from "./linha-da-lista";
import type { useMoverNaLista } from "./use-mover-na-lista";

export interface PropsDoGrupo {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  grupo: GrupoConsulta;
  colunas: ColunaPosta[];
  nomes: Nomes;
  statusDaLista: ReadonlyMap<string, Status[]>;
  tarefaAberta: string | undefined;
  selecionadas: readonly string[];
  mover: ReturnType<typeof useMoverNaLista>;
  aoSelecionar: (id: string) => void;
  aoAbrirTarefa: (id: string) => void;
}

// as 50 primeiras vêm com a consulta; "carregar mais" pagina só este grupo, 200 por vez
function useTarefasDoGrupo(p: PropsDoGrupo) {
  const [mais, setMais] = useState(false);
  const pagina = useMaisDoGrupo(p.dono, p.config, p.grupo.chave, mais);
  const paginas = pagina.data?.pages ?? [];
  const tarefas =
    mais && paginas.length > 0
      ? paginas.flatMap((x) => x.grupos[0]?.tarefas ?? [])
      : p.grupo.tarefas;
  const faltam = tarefas.length < p.grupo.total && (!mais || pagina.hasNextPage);
  const carregar = () => (mais ? void pagina.fetchNextPage() : setMais(true));
  return { tarefas, faltam, carregar, carregando: pagina.isFetching, erro: pagina.isError };
}

export function GrupoDaLista(p: PropsDoGrupo) {
  const [aberto, setAberto] = useState(true);
  const { grupo } = p;
  const nome = rotuloDoGrupo(grupo);
  const t = useTarefasDoGrupo(p);
  return (
    <section aria-label={nome} className="flex flex-col">
      <CabecalhoDoGrupo
        grupo={grupo}
        nome={nome}
        aberto={aberto}
        aoAlternar={() => setAberto((a) => !a)}
      />
      {aberto && <Linhas {...p} tarefas={t.tarefas} />}
      {aberto && t.faltam && (
        <Button
          variante="fantasma"
          className="h-8 self-start"
          disabled={t.carregando}
          onClick={t.carregar}
        >
          Carregar mais ({grupo.total - t.tarefas.length})
        </Button>
      )}
      {t.erro && <ErroPerto texto="Não foi possível carregar mais tarefas deste grupo." />}
    </section>
  );
}

interface CabecalhoProps {
  grupo: GrupoConsulta;
  nome: string;
  aberto: boolean;
  aoAlternar: () => void;
}

function CabecalhoDoGrupo({ grupo, nome, aberto, aoAlternar }: CabecalhoProps) {
  return (
    <button
      type="button"
      aria-expanded={aberto}
      onClick={aoAlternar}
      className="flex h-8 items-center gap-2 self-start rounded-md px-1 text-xs font-semibold text-texto-2 hover:bg-pairar"
    >
      <span aria-hidden className="w-3 text-muted-foreground">
        {aberto ? "▾" : "▸"}
      </span>
      {grupo.cor !== undefined && (
        <span aria-hidden className="size-2 rounded-full" style={{ backgroundColor: grupo.cor }} />
      )}
      {nome}
      <span className="font-normal tabular-nums" aria-label={`${grupo.total} tarefas`}>
        {grupo.total}
      </span>
    </button>
  );
}

function Linhas(p: PropsDoGrupo & { tarefas: TarefaNaLista[] }) {
  const ids = p.tarefas.map((x) => x.id);
  return (
    <div role="rowgroup" className="rounded-lg border bg-card">
      {arrumarSubtarefas(p.tarefas, p.config.subtarefas).map(({ tarefa, nivel }) => (
        <LinhaDaLista
          key={tarefa.id}
          linha={{ tarefa, nivel }}
          colunas={p.colunas}
          nomes={p.nomes}
          aberta={tarefa.id === p.tarefaAberta}
          selecionada={p.selecionadas.includes(tarefa.id)}
          arraste={p.mover.arraste(tarefa, p.grupo.chave, ids)}
          status={p.statusDaLista.get(tarefa.listaId ?? "") ?? []}
          aoMudarStatus={(statusId) => p.mover.mudarStatus(tarefa.id, statusId)}
          aoSelecionar={() => p.aoSelecionar(tarefa.id)}
          aoAbrir={() => p.aoAbrirTarefa(tarefa.id)}
        />
      ))}
    </div>
  );
}
