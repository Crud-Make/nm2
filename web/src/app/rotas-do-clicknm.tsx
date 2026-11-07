import { useCallback } from "react";

import { createRoute, useNavigate } from "@tanstack/react-router";

import { AbrirTarefa, TelaDoClickNM, type Aberto } from "@/features/clicknm";

import { autenticada } from "./rota-autenticada";

// ?vis= abre a visualização (055-D); ?tarefa= abre o painel lateral da tarefa (055-B)
interface Busca {
  vis?: string;
  tarefa?: string;
}

function lerBusca(busca: Record<string, unknown>): Busca {
  const lida: Busca = {};
  if (typeof busca.vis === "string") lida.vis = busca.vis;
  if (typeof busca.tarefa === "string") lida.tarefa = busca.tarefa;
  return lida;
}

// a Folha de horas (055-G): ?semana= (qualquer dia da semana) e ?usuarioId= (só o gestor escolhe)
interface BuscaDaFolha {
  semana?: string;
  usuarioId?: string;
}

function lerBuscaDaFolha(busca: Record<string, unknown>): BuscaDaFolha {
  const lida: BuscaDaFolha = {};
  if (typeof busca.semana === "string") lida.semana = busca.semana;
  if (typeof busca.usuarioId === "string") lida.usuarioId = busca.usuarioId;
  return lida;
}

const CAMINHO = { lista: "listas", espaco: "espacos", pasta: "pastas" } as const;

function caminhoDe(aberto: Aberto) {
  return "id" in aberto
    ? `/clicknm/${CAMINHO[aberto.tipo]}/${aberto.id}`
    : `/clicknm/${aberto.tipo}`;
}

function useIrPara() {
  const navegar = useNavigate();
  return (aberto: Aberto, search: Busca) => {
    if (aberto.tipo === "tudo") return void navegar({ to: "/clicknm/tudo", search });
    if (aberto.tipo === "minhas") return void navegar({ to: "/clicknm/minhas", search });
    if (aberto.tipo === "espaco") {
      return void navegar({ to: "/clicknm/espacos/$id", params: { id: aberto.id }, search });
    }
    if (aberto.tipo === "pasta") {
      return void navegar({ to: "/clicknm/pastas/$id", params: { id: aberto.id }, search });
    }
    void navegar({ to: "/clicknm/listas/$listaId", params: { listaId: aberto.id }, search });
  };
}

interface RotaProps {
  aberto: Aberto | undefined;
  busca: Busca;
  importando?: boolean;
  // a rota /clicknm/folha passa a busca dela; as outras, nada
  folha?: BuscaDaFolha;
  metas?: boolean;
}

// a tarefa da faixa do cronômetro ou da folha abre no painel do nó aberto; sem nó, pela rota da tarefa
function useIrParaTarefa(aberto: Aberto | undefined, busca: Busca) {
  const irPara = useIrPara();
  const navegar = useNavigate();
  return (id: string) => {
    if (aberto !== undefined) return irPara(aberto, { ...busca, tarefa: id });
    void navegar({ to: "/clicknm/tarefas/$tarefaId", params: { tarefaId: id } });
  };
}

function useFolha(filtro: BuscaDaFolha | undefined) {
  const navegar = useNavigate();
  return {
    aberta: filtro !== undefined,
    filtro: filtro ?? {},
    aoAbrir: () => void navegar({ to: "/clicknm/folha" }),
    aoMudar: (search: BuscaDaFolha) => void navegar({ to: "/clicknm/folha", search }),
  };
}

function RotaDoClickNM({ aberto, busca, importando = false, folha, metas = false }: RotaProps) {
  const irPara = useIrPara();
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
  const irParaTarefa = useIrParaTarefa(aberto, busca);
  const daFolha = useFolha(folha);
  return (
    <TelaDoClickNM
      aberto={aberto}
      visId={busca.vis}
      tarefaId={busca.tarefa}
      podeConfigurar={usuario.papel !== "atendente"}
      importacao={{
        aberta: importando,
        aoAbrir: () => void navegar({ to: "/clicknm/importar" }),
        aoFechar: () => void navegar({ to: "/clicknm" }),
      }}
      folha={daFolha}
      metas={{ aberta: metas, aoAbrir: () => void navegar({ to: "/clicknm/metas" }) }}
      aoIrParaTarefa={irParaTarefa}
      aoAbrirAutomacoes={
        usuario.papel === "admin"
          ? () => void navegar({ to: "/automacoes", search: { alvo: "tarefa" } })
          : undefined
      }
      linkDe={(no, vis) => `${window.location.origin}${caminhoDe(no)}?vis=${vis}`}
      aoAbrir={(no, vis) => irPara(no, vis === undefined ? {} : { vis })}
      aoTrocarVis={(vis) =>
        aberto !== undefined && irPara(aberto, vis === undefined ? {} : { vis })
      }
      aoAbrirTarefa={(id) =>
        aberto !== undefined &&
        irPara(aberto, id === undefined ? { vis: busca.vis } : { ...busca, tarefa: id })
      }
    />
  );
}

const clicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm",
  component: () => <RotaDoClickNM aberto={undefined} busca={{}} />,
});

// a tela Importar do ClickUp (055-K) e o link do aviso importacao_falhou; só para quem pode configurar
const importarDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/importar",
  component: () => <RotaDoClickNM aberto={undefined} busca={{}} importando />,
});

const folhaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/folha",
  validateSearch: lerBuscaDaFolha,
  component: function RotaDaFolha() {
    return <RotaDoClickNM aberto={undefined} busca={{}} folha={folhaDoClicknm.useSearch()} />;
  },
});

// as Metas do ClickNM (055-H)
const metasDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/metas",
  component: () => <RotaDoClickNM aberto={undefined} busca={{}} metas />,
});

const listaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/listas/$listaId",
  validateSearch: lerBusca,
  component: function RotaDaLista() {
    const { listaId } = listaDoClicknm.useParams();
    return (
      <RotaDoClickNM aberto={{ tipo: "lista", id: listaId }} busca={listaDoClicknm.useSearch()} />
    );
  },
});

const espacoDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/espacos/$id",
  validateSearch: lerBusca,
  component: function RotaDoEspaco() {
    const { id } = espacoDoClicknm.useParams();
    return <RotaDoClickNM aberto={{ tipo: "espaco", id }} busca={espacoDoClicknm.useSearch()} />;
  },
});

const pastaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/pastas/$id",
  validateSearch: lerBusca,
  component: function RotaDaPasta() {
    const { id } = pastaDoClicknm.useParams();
    return <RotaDoClickNM aberto={{ tipo: "pasta", id }} busca={pastaDoClicknm.useSearch()} />;
  },
});

const tudoDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/tudo",
  validateSearch: lerBusca,
  component: () => <RotaDoClickNM aberto={{ tipo: "tudo" }} busca={tudoDoClicknm.useSearch()} />,
});

const minhasDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/minhas",
  validateSearch: lerBusca,
  component: () => (
    <RotaDoClickNM aberto={{ tipo: "minhas" }} busca={minhasDoClicknm.useSearch()} />
  ),
});

// o link dos avisos de comentário: /clicknm/tarefas/<id> vira a lista da tarefa com o painel aberto
const tarefaDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/tarefas/$tarefaId",
  component: function RotaDaTarefa() {
    const { tarefaId } = tarefaDoClicknm.useParams();
    const navegar = useNavigate();
    const aoAchar = useCallback(
      (listaId: string, id: string) =>
        void navegar({
          to: "/clicknm/listas/$listaId",
          params: { listaId },
          search: { tarefa: id },
          replace: true,
        }),
      [navegar],
    );
    return <AbrirTarefa tarefaId={tarefaId} aoAchar={aoAchar} />;
  },
});

export const rotasDoClickNM = [
  clicknm,
  importarDoClicknm,
  folhaDoClicknm,
  metasDoClicknm,
  listaDoClicknm,
  espacoDoClicknm,
  pastaDoClicknm,
  tudoDoClicknm,
  minhasDoClicknm,
  tarefaDoClicknm,
] as const;
