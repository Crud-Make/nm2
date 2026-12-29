import { cn } from "cn";
import { useState } from "react";

import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useArvore } from "../api/arvore";
import type { FiltroDaFolha } from "../api/tempo";
import type { Espaco } from "../api/tipos";
import { chaveDaAcao, type Acao } from "./acoes";
import { BarraDaArvore } from "./barra-da-arvore";
import { CadastroDeTags } from "./cadastros/cadastro-de-tags";
import { CadastroDeTipos } from "./cadastros/cadastro-de-tipos";
import { CamposDaLista } from "./config-campos/campos-da-lista";
import { GerenciadorDeCampos } from "./config-campos/gerenciador-de-campos";
import { EditorDoNo } from "./editor-do-no";
import { FormularioDoNo } from "./formulario-do-no";
import { FormulariosDaLista } from "./formularios/formularios-da-lista";
import { ImportarDoClickUp } from "./importar/importar-do-clickup";
import { Lixeira } from "./lixeira";
import { TelaDeMetas } from "./metas/tela-de-metas";
import { NoAberto, type Aberto } from "./no-aberto";
import { PainelDaTarefa } from "./painel/painel-da-tarefa";
import { AtivarSprints } from "./sprints/ativar-sprints";
import { ConfigDasSprints } from "./sprints/config-das-sprints";
import { FaixaDoCronometro } from "./tempo/faixa-do-cronometro";
import { FolhaDeHoras } from "./tempo/folha-de-horas";

interface Props {
  aberto: Aberto | undefined;
  visId: string | undefined;
  tarefaId: string | undefined;
  podeConfigurar: boolean;
  linkDe: (aberto: Aberto, visId: string) => string;
  aoAbrir: (aberto: Aberto, visId?: string) => void;
  aoTrocarVis: (visId: string | undefined) => void;
  // undefined fecha o painel da tarefa
  aoAbrirTarefa: (id: string | undefined) => void;
  // a tela de importação mora na rota /clicknm/importar (o link do aviso importacao_falhou)
  importacao?: { aberta: boolean; aoAbrir: () => void; aoFechar: () => void };
  // a Folha de horas mora na rota /clicknm/folha (055-G)
  folha?: {
    aberta: boolean;
    filtro: FiltroDaFolha;
    aoAbrir: () => void;
    aoMudar: (filtro: FiltroDaFolha) => void;
  };
  // as Metas moram na rota /clicknm/metas (055-H)
  metas?: { aberta: boolean; aoAbrir: () => void };
  // abre uma tarefa de qualquer lista: a da faixa do cronômetro e as da folha
  aoIrParaTarefa: (id: string) => void;
  // as regras de automação de tarefa (055-E3); só quem pode mexer nelas recebe
  aoAbrirAutomacoes?: () => void;
  // a tela cheia de editar o layout do painel (055-I2), na rota /clicknm/paineis/<id>/layout
  aoEditarLayout?: (visId: string) => void;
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

// Folha de horas e Metas: fecha o painel do gestor antes de ir para a rota
function fechandoAntes(abrir: (() => void) | undefined, fecharAcao: () => void) {
  if (abrir === undefined) return undefined;
  return () => {
    fecharAcao();
    abrir();
  };
}

// importar, Folha de horas e Metas: o item da barra fica marcado só sem painel do gestor aberto
function atalhosDaBarra(p: Props, acao: Acao | undefined, fecharAcao: () => void) {
  return {
    aoImportar: aoImportarDe(p, fecharAcao),
    folhaAberta: p.folha?.aberta === true && acao === undefined,
    aoAbrirFolha: fechandoAntes(p.folha?.aoAbrir, fecharAcao),
    metasAbertas: p.metas?.aberta === true && acao === undefined,
    aoAbrirMetas: fechandoAntes(p.metas?.aoAbrir, fecharAcao),
  };
}

// no celular a importação usa a largura toda; o Fechar volta para a árvore
function classeDaArvore(p: Props, acao: Acao | undefined) {
  const importando = p.podeConfigurar && p.importacao?.aberta === true && acao === undefined;
  return cn("w-64 shrink-0 overflow-y-auto border-r pr-3", importando && "max-md:hidden");
}

export function TelaDoClickNM(p: Props) {
  const [arquivados, setArquivados] = useState(false);
  const arvore = useArvore(arquivados);
  const [acao, setAcao] = useState<Acao>();
  if (arvore.isPending) return <CarregandoArvore />;
  if (arvore.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os espaços e listas."
        aoTentar={() => void arvore.refetch()}
      />
    );
  }
  const abrir = (aberto: Aberto) => {
    setAcao(undefined);
    p.aoAbrir(aberto);
  };
  return (
    <div className="flex h-full min-h-0 flex-col">
      <AvisoDeFalha consulta={arvore} />
      <FaixaDoCronometro aoAbrirTarefa={p.aoIrParaTarefa} />
      <div className="flex min-h-0 flex-1 gap-4 p-4">
        <aside className={classeDaArvore(p, acao)}>
          <BarraDaArvore
            {...p}
            espacos={arvore.data}
            aoAbrir={abrir}
            aoAgir={setAcao}
            arquivados={arquivados}
            aoMostrarArquivados={setArquivados}
            {...atalhosDaBarra(p, acao, () => setAcao(undefined))}
          />
        </aside>
        <main className="min-w-0 flex-1 overflow-y-auto">
          <Principal {...p} espacos={arvore.data} acao={acao} aoAgir={setAcao} />
        </main>
        <Painel {...p} />
      </div>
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
        aoAgir={p.aoAgir}
        aoFechar={() => p.aoAgir(undefined)}
      />
    );
  }
  if (p.podeConfigurar && p.importacao?.aberta === true) {
    return <ImportarDoClickUp aoFechar={p.importacao.aoFechar} aoAbrirTarefa={p.aoIrParaTarefa} />;
  }
  if (p.folha?.aberta === true) {
    return (
      <FolhaDeHoras
        filtro={p.folha.filtro}
        aoMudar={p.folha.aoMudar}
        aoAbrirTarefa={p.aoIrParaTarefa}
      />
    );
  }
  if (p.metas?.aberta === true) return <TelaDeMetas podeGerir={p.podeConfigurar} />;
  return <NoAberto {...p} aoAgir={p.aoAgir} />;
}

// o painel do gestor que toma o lugar da lista; a key remonta ao trocar de nó
function Configuracao(p: {
  acao: Acao;
  espacos: Espaco[];
  aoAgir: (acao: Acao) => void;
  aoFechar: () => void;
}) {
  const { acao, aoFechar } = p;
  if (acao.tipo === "status" || acao.tipo === "funcoes") {
    return <EditorDoNo no={acao.no} aba={acao.tipo} aoAgir={p.aoAgir} aoFechar={aoFechar} />;
  }
  if (acao.tipo === "lixeira") return <Lixeira aoFechar={aoFechar} />;
  if (acao.tipo === "tags") return <CadastroDeTags espaco={acao.espaco} aoFechar={aoFechar} />;
  if (acao.tipo === "tipos") return <CadastroDeTipos aoFechar={aoFechar} />;
  if (acao.tipo === "campos")
    return <GerenciadorDeCampos espacos={p.espacos} aoFechar={aoFechar} />;
  if (acao.tipo === "campos-da-lista") {
    return <CamposDaLista lista={acao.lista} espacos={p.espacos} aoFechar={aoFechar} />;
  }
  if (acao.tipo === "ativar-sprints")
    return <AtivarSprints espaco={acao.espaco} aoFechar={aoFechar} />;
  if (acao.tipo === "sprints") {
    return <ConfigDasSprints pastaId={acao.pasta.id} nome={acao.pasta.nome} aoFechar={aoFechar} />;
  }
  if (acao.tipo === "formularios")
    return <FormulariosDaLista lista={acao.lista} aoFechar={aoFechar} />;
  return <FormularioDoNo acao={acao} aoFechar={aoFechar} />;
}
