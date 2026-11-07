import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useArvore } from "../api/arvore";
import type { Espaco, Lista } from "../api/tipos";
import { chaveDaAcao, type Acao } from "./acoes";
import { BarraDaArvore } from "./barra-da-arvore";
import { CadastroDeTags } from "./cadastros/cadastro-de-tags";
import { CadastroDeTipos } from "./cadastros/cadastro-de-tipos";
import { CamposDaLista } from "./config-campos/campos-da-lista";
import { GerenciadorDeCampos } from "./config-campos/gerenciador-de-campos";
import { EditorDeStatus } from "./editor-de-status";
import { FormularioDoNo } from "./formulario-do-no";
import { ImportarDoClickUp } from "./importar/importar-do-clickup";
import { PaginaDaLista } from "./pagina-da-lista";
import { PainelDaTarefa } from "./painel/painel-da-tarefa";

interface Props {
  listaId: string | undefined;
  tarefaId: string | undefined;
  podeConfigurar: boolean;
  aoAbrirLista: (id: string) => void;
  // undefined fecha o painel da tarefa
  aoAbrirTarefa: (id: string | undefined) => void;
  // a tela de importação mora na rota /clicknm/importar (o link do aviso importacao_falhou)
  importacao?: { aberta: boolean; aoAbrir: () => void; aoFechar: () => void };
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

// o botão da árvore leva à rota /clicknm/importar, só para quem configura
function aoImportarDe(p: Props, fecharAcao: () => void) {
  const { importacao } = p;
  if (!p.podeConfigurar || importacao === undefined) return undefined;
  return () => {
    fecharAcao();
    importacao.aoAbrir();
  };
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
          aoImportar={aoImportarDe(p, () => setAcao(undefined))}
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
  if (p.acao !== undefined) {
    return (
      <Configuracao
        key={chaveDaAcao(p.acao)}
        acao={p.acao}
        espacos={p.espacos}
        aoFechar={() => p.aoAgir(undefined)}
      />
    );
  }
  if (p.podeConfigurar && p.importacao?.aberta === true) {
    return <ImportarDoClickUp aoFechar={p.importacao.aoFechar} />;
  }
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
      aoCampos={() => p.aoAgir({ tipo: "campos-da-lista", lista })}
    />
  );
}

// o painel do gestor que toma o lugar da lista; a key remonta ao trocar de nó
function Configuracao(p: { acao: Acao; espacos: Espaco[]; aoFechar: () => void }) {
  const { acao, aoFechar } = p;
  if (acao.tipo === "status") return <EditorDeStatus no={acao.no} aoFechar={aoFechar} />;
  if (acao.tipo === "tags") return <CadastroDeTags espaco={acao.espaco} aoFechar={aoFechar} />;
  if (acao.tipo === "tipos") return <CadastroDeTipos aoFechar={aoFechar} />;
  if (acao.tipo === "campos")
    return <GerenciadorDeCampos espacos={p.espacos} aoFechar={aoFechar} />;
  if (acao.tipo === "campos-da-lista") {
    return <CamposDaLista lista={acao.lista} espacos={p.espacos} aoFechar={aoFechar} />;
  }
  return <FormularioDoNo acao={acao} aoFechar={aoFechar} />;
}
