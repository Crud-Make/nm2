import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useArvore } from "../api/arvore";
import type { Espaco, Lista } from "../api/tipos";
import { chaveDaAcao, type Acao } from "./acoes";
import { BarraDaArvore } from "./barra-da-arvore";
import { CadastroDeTags } from "./cadastros/cadastro-de-tags";
import { CadastroDeTipos } from "./cadastros/cadastro-de-tipos";
import { EditorDeStatus } from "./editor-de-status";
import { FormularioDoNo } from "./formulario-do-no";
import { PaginaDaLista } from "./pagina-da-lista";
import { PainelDaTarefa } from "./painel/painel-da-tarefa";

interface Props {
  listaId: string | undefined;
  tarefaId: string | undefined;
  podeConfigurar: boolean;
  aoAbrirLista: (id: string) => void;
  // undefined fecha o painel da tarefa
  aoAbrirTarefa: (id: string | undefined) => void;
}

function todasAsListas(espacos: readonly Espaco[]): Lista[] {
  return espacos.flatMap((e) => [...e.listas, ...e.pastas.flatMap((p) => p.listas)]);
}

function CarregandoArvore() {
  return (
    <Carregando rotulo="Carregando o ClickNM">
      <div className="flex gap-4 p-4">
        <Esqueleto className="h-80 w-64" />
        <Esqueleto className="h-80 flex-1" />
      </div>
    </Carregando>
  );
}

export function TelaDoClickNM(p: Props) {
  const arvore = useArvore();
  const [acao, setAcao] = useState<Acao>();
  if (arvore.isPending) return <CarregandoArvore />;
  if (arvore.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os espaços e listas."
        aoTentar={() => void arvore.refetch()}
      />
    );
  }
  const abrirLista = (id: string) => {
    setAcao(undefined);
    p.aoAbrirLista(id);
  };
  return (
    <div className="flex h-full min-h-0 gap-4 p-4">
      <aside className="w-64 shrink-0 overflow-y-auto border-r pr-3">
        <BarraDaArvore
          {...p}
          espacos={arvore.data}
          listaAberta={p.listaId}
          aoAbrirLista={abrirLista}
          aoAgir={setAcao}
        />
      </aside>
      <main className="min-w-0 flex-1 overflow-y-auto">
        <Principal {...p} espacos={arvore.data} acao={acao} aoAgir={setAcao} />
      </main>
      <Painel {...p} />
    </div>
  );
}

function Painel({ tarefaId, aoAbrirTarefa }: Props) {
  if (tarefaId === undefined) return null;
  return (
    <PainelDaTarefa
      key={tarefaId}
      tarefaId={tarefaId}
      aoAbrirTarefa={aoAbrirTarefa}
      aoFechar={() => aoAbrirTarefa(undefined)}
    />
  );
}

function Principal(
  p: Props & {
    espacos: Espaco[];
    acao: Acao | undefined;
    aoAgir: (acao: Acao | undefined) => void;
  },
) {
  const fechar = () => p.aoAgir(undefined);
  if (p.acao?.tipo === "status")
    return <EditorDeStatus key={chaveDaAcao(p.acao)} no={p.acao.no} aoFechar={fechar} />;
  if (p.acao?.tipo === "tags")
    return <CadastroDeTags key={chaveDaAcao(p.acao)} espaco={p.acao.espaco} aoFechar={fechar} />;
  if (p.acao?.tipo === "tipos") return <CadastroDeTipos aoFechar={fechar} />;
  if (p.acao !== undefined)
    return <FormularioDoNo key={chaveDaAcao(p.acao)} acao={p.acao} aoFechar={fechar} />;
  const listas = todasAsListas(p.espacos);
  const lista = listas.find((l) => l.id === p.listaId);
  if (lista === undefined) {
    const titulo =
      listas.length === 0 ? "Nenhuma lista ainda" : "Escolha uma lista na barra ao lado";
    return <EstadoVazio titulo={titulo} />;
  }
  return (
    <PaginaDaLista
      key={lista.id}
      lista={lista}
      listas={listas}
      podeConfigurar={p.podeConfigurar}
      tarefaAberta={p.tarefaId}
      aoAbrirTarefa={p.aoAbrirTarefa}
      aoEditarStatus={() => p.aoAgir({ tipo: "status", no: { tipo: "lista", lista } })}
    />
  );
}
