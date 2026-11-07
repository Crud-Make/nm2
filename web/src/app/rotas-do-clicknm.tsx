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
}

function RotaDoClickNM({ aberto, busca, importando = false }: RotaProps) {
  const irPara = useIrPara();
  const navegar = useNavigate();
  const { usuario } = autenticada.useRouteContext();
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
  listaDoClicknm,
  espacoDoClicknm,
  pastaDoClicknm,
  tudoDoClicknm,
  minhasDoClicknm,
  tarefaDoClicknm,
] as const;
